package npd

import (
	"context"
	"net/http"
	"time"
)

// LoginByPassword выполняет авторизацию по логину (ИНН/телефон/email) и
// паролю личного кабинета ФНС (ЛК ФЛ). При успехе токен сохраняется внутри
// клиента и возвращается копия.
//
// Эндпоинт: POST /api/v1/auth/lkfl
func (c *Client) LoginByPassword(ctx context.Context, username, password string) (*Token, error) {
	body := struct {
		Username   string      `json:"username"`
		Password   string      `json:"password"`
		DeviceInfo *DeviceInfo `json:"deviceInfo"`
	}{
		Username:   username,
		Password:   password,
		DeviceInfo: c.Device(),
	}

	req, err := c.newRequest(ctx, http.MethodPost, "v1/auth/lkfl", body)
	if err != nil {
		return nil, err
	}

	tok := new(Token)
	if _, err := c.do(req, tok); err != nil {
		return nil, err
	}
	c.SetToken(tok)
	return c.Token(), nil
}

// PhoneChallenge — результат запуска SMS-авторизации.
type PhoneChallenge struct {
	ChallengeToken string    `json:"challengeToken"`
	ExpireDate     time.Time `json:"expireDate"`
	ExpireIn       int       `json:"expireIn"`
}

// StartPhoneLogin инициирует авторизацию по номеру телефона: API отправит
// SMS с кодом подтверждения. Телефон передаётся в формате 79XXXXXXXXX.
//
// Эндпоинт: POST /api/v2/auth/challenge/sms/start
func (c *Client) StartPhoneLogin(ctx context.Context, phone string) (*PhoneChallenge, error) {
	body := struct {
		Phone               string `json:"phone"`
		RequireTpToBeActive bool   `json:"requireTpToBeActive"`
	}{
		Phone:               phone,
		RequireTpToBeActive: true,
	}

	req, err := c.newRequest(ctx, http.MethodPost, "v2/auth/challenge/sms/start", body)
	if err != nil {
		return nil, err
	}

	res := new(PhoneChallenge)
	if _, err := c.do(req, res); err != nil {
		return nil, err
	}
	return res, nil
}

// PhoneLoginResult — результат завершения SMS-авторизации.
// Содержит токен и DeviceID, который использовался при запросе и должен
// быть сохранён клиентом для последующих запросов и refresh-flow.
type PhoneLoginResult struct {
	Token    *Token
	DeviceID string
}

// VerifyPhoneLogin завершает авторизацию по телефону, отправляя SMS-код
// и challengeToken, полученный из StartPhoneLogin. Токен сохраняется
// внутри клиента; DeviceID берётся из текущего DeviceInfo клиента.
//
// Эндпоинт: POST /api/v1/auth/challenge/sms/verify
func (c *Client) VerifyPhoneLogin(ctx context.Context, phone, code, challengeToken string) (*PhoneLoginResult, error) {
	body := struct {
		Phone          string      `json:"phone"`
		Code           string      `json:"code"`
		ChallengeToken string      `json:"challengeToken"`
		DeviceInfo     *DeviceInfo `json:"deviceInfo"`
	}{
		Phone:          phone,
		Code:           code,
		ChallengeToken: challengeToken,
		DeviceInfo:     c.Device(),
	}

	req, err := c.newRequest(ctx, http.MethodPost, "v1/auth/challenge/sms/verify", body)
	if err != nil {
		return nil, err
	}

	tok := new(Token)
	if _, err := c.do(req, tok); err != nil {
		return nil, err
	}

	// Если эндпоинт вернул только refresh-token — обменяем его на access.
	if tok.AccessToken == "" && tok.RefreshToken != "" {
		c.mu.Lock()
		c.token = tok
		c.mu.Unlock()
		if _, err := c.RefreshAccessToken(ctx); err != nil {
			return nil, err
		}
		tok = c.Token()
	} else {
		c.SetToken(tok)
	}

	return &PhoneLoginResult{Token: c.Token(), DeviceID: c.DeviceID()}, nil
}

// LoginByPhone — высокоуровневая обёртка для интерактивного SMS-флоу.
// askCode вызывается после отправки SMS и должен вернуть код, введённый
// пользователем.
func (c *Client) LoginByPhone(ctx context.Context, phone string, askCode func(ctx context.Context, ch *PhoneChallenge) (string, error)) (*PhoneLoginResult, error) {
	ch, err := c.StartPhoneLogin(ctx, phone)
	if err != nil {
		return nil, err
	}
	code, err := askCode(ctx, ch)
	if err != nil {
		return nil, err
	}
	return c.VerifyPhoneLogin(ctx, phone, code, ch.ChallengeToken)
}

// RefreshAccessToken обновляет access-токен по сохранённому refresh-токену
// (перевыпуск токена). Заголовок Authorization для этого запроса не требуется
// — refresh-токен передаётся в теле запроса вместе с DeviceInfo.
//
// Эндпоинт: POST /api/v1/auth/token
//
// Формат запроса:
//
//	{
//	  "refreshToken": "<jwt-refresh>",
//	  "deviceInfo": {
//	    "sourceDeviceId": "<deviceId>",
//	    "sourceType":     "WEB",
//	    "appVersion":     "1.0.0",
//	    "metaDetails": { "userAgent": "<UA>" }
//	  }
//	}
//
// Формат ответа:
//
//	{
//	  "refreshToken":          "<jwt-refresh>",   // может остаться прежним
//	  "refreshTokenExpiresIn": null,              // обычно null (бессрочный)
//	  "token":                 "<jwt-access>",    // новый access-токен
//	  "tokenExpireIn":         "2026-04-26T12:02:47.556Z"
//	}
//
// Поведение метода:
//   - DeviceInfo (включая sourceDeviceId) берётся из текущего клиента и
//     должен совпадать с тем, что использовался при первичной авторизации,
//     иначе сервер вернёт ошибку.
//   - Новый access-токен и время его жизни всегда обновляются в клиенте.
//   - refreshToken и refreshTokenExpiresIn перезаписываются только если
//     сервер прислал непустые значения — это позволяет ротации refresh
//     работать прозрачно, не теряя действующий refresh при null-ответе.
//   - После успешного обновления состояние сохраняется через persistEnv.
//
// Возможные ошибки: ErrNoRefreshToken — если refresh-токен отсутствует
// в клиенте; HTTP/декодинг — пробрасываются как есть из транспорта.
func (c *Client) RefreshAccessToken(ctx context.Context) (*Token, error) {
	c.mu.RLock()
	rt := ""
	if c.token != nil {
		rt = c.token.RefreshToken
	}
	c.mu.RUnlock()
	if rt == "" {
		return nil, ErrNoRefreshToken
	}

	body := struct {
		RefreshToken string      `json:"refreshToken"`
		DeviceInfo   *DeviceInfo `json:"deviceInfo"`
	}{
		RefreshToken: rt,
		DeviceInfo:   c.Device(),
	}

	req, err := c.newRequest(ctx, http.MethodPost, "v1/auth/token", body)
	if err != nil {
		return nil, err
	}

	tok := new(Token)
	if _, err := c.do(req, tok); err != nil {
		return nil, err
	}

	c.mu.Lock()
	if c.token == nil {
		c.token = tok
	} else {
		c.token.AccessToken = tok.AccessToken
		c.token.TokenExpireIn = tok.TokenExpireIn
		if tok.RefreshToken != "" {
			c.token.RefreshToken = tok.RefreshToken
		}
		if !tok.RefreshTokenExpiresIn.IsZero() {
			c.token.RefreshTokenExpiresIn = tok.RefreshTokenExpiresIn
		}
		if tok.Profile != nil {
			c.token.Profile = tok.Profile
		}
	}
	c.mu.Unlock()
	c.persistEnv()
	return c.Token(), nil
}

// ensureAccess убеждается, что у клиента есть валидный access-токен.
// При необходимости выполняется refresh.
func (c *Client) ensureAccess(ctx context.Context) error {
	c.mu.RLock()
	tok := c.token
	c.mu.RUnlock()
	if tok == nil {
		return ErrNoAccessToken
	}
	if !tok.IsAccessExpired() {
		return nil
	}
	if tok.RefreshToken == "" {
		return ErrAccessTokenExpired
	}
	_, err := c.RefreshAccessToken(ctx)
	return err
}

// Logout завершает сеанс на сервере и очищает токен в клиенте.
//
// Эндпоинт: POST /api/v1/auth/esia/logout
func (c *Client) Logout(ctx context.Context) error {
	req, err := c.authedRequest(ctx, http.MethodPost, "v1/auth/esia/logout", nil)
	if err != nil {
		return err
	}
	if _, err := c.do(req, nil); err != nil {
		return err
	}
	c.mu.Lock()
	c.token = nil
	c.mu.Unlock()
	c.persistEnv()
	return nil
}
