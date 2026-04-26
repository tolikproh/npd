package npd

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

const (
	defaultBaseURL   = "https://lknpd.nalog.ru/api/"
	defaultUserAgent = "Mozilla/5.0 (Macintosh; Intel Mac OS X 11_2_2) AppleWebKit/537.36 " +
		"(KHTML, like Gecko) Chrome/88.0.4324.192 Safari/537.36"
	defaultTimeout = 30 * time.Second
)

// Token описывает пару токенов, получаемых от API.
type Token struct {
	AccessToken           string    `json:"token"`
	TokenExpireIn         time.Time `json:"tokenExpireIn"`
	RefreshToken          string    `json:"refreshToken"`
	RefreshTokenExpiresIn time.Time `json:"refreshTokenExpiresIn,omitempty"`
	Profile               *Profile  `json:"profile,omitempty"`
}

// IsAccessExpired сообщает, истёк ли срок действия access-токена.
func (t *Token) IsAccessExpired() bool {
	if t == nil || t.AccessToken == "" {
		return true
	}
	if t.TokenExpireIn.IsZero() {
		return false
	}
	return time.Now().After(t.TokenExpireIn)
}

// Profile — информация о пользователе из GET /api/v1/user.
// Нужен, в частности, для получения ИНН для построения ссылки на чек.
type Profile struct {
	ID                       int64      `json:"id"`
	DisplayName              string     `json:"displayName"`
	LastName                 *string    `json:"lastName"`
	MiddleName               *string    `json:"middleName"`
	Email                    string     `json:"email"`
	Phone                    string     `json:"phone"`
	Inn                      string     `json:"inn"`
	Snils                    string     `json:"snils"`
	Login                    string     `json:"login"`
	Status                   string     `json:"status"`
	AvatarExists             bool       `json:"avatarExists"`
	HideCancelledReceipt     bool       `json:"hideCancelledReceipt"`
	RestrictedMode           bool       `json:"restrictedMode"`
	InitialRegistrationDate  *time.Time `json:"initialRegistrationDate"`
	RegistrationDate         *time.Time `json:"registrationDate"`
	FirstReceiptRegisterTime *time.Time `json:"firstReceiptRegisterTime"`
	FirstReceiptCancelTime   *time.Time `json:"firstReceiptCancelTime"`
	RegisterAvailable        *bool      `json:"registerAvailable"`
	PfrURL                   string     `json:"pfrUrl"`
}

// Client — основной клиент библиотеки.
type Client struct {
	httpClient *http.Client
	baseURL    *url.URL
	userAgent  string
	timezone   *time.Location

	mu     sync.RWMutex
	token  *Token
	device *DeviceInfo
	env    *envPersister
}

// Option настраивает Client при создании.
type Option func(*Client)

// WithHTTPClient задаёт пользовательский *http.Client.
func WithHTTPClient(h *http.Client) Option {
	return func(c *Client) {
		if h != nil {
			c.httpClient = h
		}
	}
}

// WithBaseURL переопределяет базовый URL API (по умолчанию lknpd.nalog.ru).
// URL должен заканчиваться слешем.
func WithBaseURL(raw string) Option {
	return func(c *Client) {
		if raw == "" {
			return
		}
		if !strings.HasSuffix(raw, "/") {
			raw += "/"
		}
		if u, err := url.Parse(raw); err == nil {
			c.baseURL = u
		}
	}
}

// WithUserAgent задаёт User-Agent для всех запросов.
func WithUserAgent(ua string) Option {
	return func(c *Client) {
		if ua != "" {
			c.userAgent = ua
		}
	}
}

// WithTimezone задаёт часовой пояс, в котором будут формироваться даты в
// чеках (например, "Europe/Moscow"). По умолчанию используется time.Local.
func WithTimezone(tz string) Option {
	return func(c *Client) {
		if tz == "" {
			return
		}
		if loc, err := time.LoadLocation(tz); err == nil {
			c.timezone = loc
		}
	}
}

// WithDevice фиксирует DeviceInfo (с конкретным DeviceID и UserAgent).
func WithDevice(d *DeviceInfo) Option {
	return func(c *Client) {
		if d != nil {
			c.device = d
		}
	}
}

// WithToken восстанавливает клиент из ранее сохранённого токена.
func WithToken(t *Token) Option {
	return func(c *Client) {
		if t != nil {
			c.token = t
		}
	}
}

// NewClient создаёт клиент с дефолтными настройками.
func NewClient(opts ...Option) *Client {
	base, _ := url.Parse(defaultBaseURL)
	c := &Client{
		httpClient: &http.Client{Timeout: defaultTimeout},
		baseURL:    base,
		userAgent:  defaultUserAgent,
		timezone:   time.Local,
		// По умолчанию включаем сохранение токенов в переменные окружения
		// процесса, чтобы их можно было переиспользовать. Отключить можно
		// через WithoutEnvPersist.
		env: &envPersister{prefix: DefaultEnvPrefix, enabled: true},
	}
	for _, o := range opts {
		o(c)
	}
	if c.device == nil {
		c.device = NewDeviceInfo("")
	}
	if c.device.MetaDetails.UserAgent == "" {
		c.device.MetaDetails.UserAgent = c.userAgent
	}
	// Если токен и/или DeviceID были загружены из ENV/переданы через
	// опции — синхронизируем переменные окружения.
	c.persistEnv()
	return c
}

// Token возвращает копию текущего токена (или nil, если ещё не залогинены).
func (c *Client) Token() *Token {
	c.mu.RLock()
	defer c.mu.RUnlock()
	if c.token == nil {
		return nil
	}
	tk := *c.token
	return &tk
}

// SetToken вручную устанавливает токен. Если включён EnvPersist —
// токен дополнительно сохраняется в переменные окружения процесса.
func (c *Client) SetToken(t *Token) {
	c.mu.Lock()
	c.token = t
	c.mu.Unlock()
	c.persistEnv()
}

// Device возвращает текущий DeviceInfo (с DeviceID).
func (c *Client) Device() *DeviceInfo {
	c.mu.RLock()
	defer c.mu.RUnlock()
	d := *c.device
	return &d
}

// DeviceID возвращает идентификатор устройства, использующийся клиентом.
func (c *Client) DeviceID() string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.device.SourceDeviceID
}

// Timezone возвращает текущий часовой пояс клиента.
func (c *Client) Timezone() *time.Location { return c.timezone }

// newRequest собирает HTTP-запрос, сериализуя body в JSON (если не nil).
func (c *Client) newRequest(ctx context.Context, method, refPath string, body any) (*http.Request, error) {
	if ctx == nil {
		return nil, ErrNilContext
	}
	u, err := c.baseURL.Parse(refPath)
	if err != nil {
		return nil, fmt.Errorf("npd: parse url: %w", err)
	}

	var rdr io.Reader
	if body != nil {
		buf := &bytes.Buffer{}
		enc := json.NewEncoder(buf)
		enc.SetEscapeHTML(false)
		if err := enc.Encode(body); err != nil {
			return nil, fmt.Errorf("npd: encode body: %w", err)
		}
		rdr = buf
	}

	req, err := http.NewRequestWithContext(ctx, method, u.String(), rdr)
	if err != nil {
		return nil, err
	}

	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	req.Header.Set("Accept", "application/json, text/plain, */*")
	req.Header.Set("Accept-Language", "ru-RU,ru;q=0.9,en-US;q=0.8,en;q=0.7")
	req.Header.Set("Referer", "https://lknpd.nalog.ru/")
	req.Header.Set("Referrer-Policy", "strict-origin-when-cross-origin")
	if c.userAgent != "" {
		req.Header.Set("User-Agent", c.userAgent)
	}
	return req, nil
}

// authedRequest добавляет Bearer-токен (с авто-рефрешем при необходимости).
func (c *Client) authedRequest(ctx context.Context, method, refPath string, body any) (*http.Request, error) {
	if err := c.ensureAccess(ctx); err != nil {
		return nil, err
	}
	req, err := c.newRequest(ctx, method, refPath, body)
	if err != nil {
		return nil, err
	}
	c.mu.RLock()
	if c.token != nil {
		req.Header.Set("Authorization", "Bearer "+c.token.AccessToken)
	}
	c.mu.RUnlock()
	return req, nil
}

// do выполняет запрос и декодирует JSON-ответ в out (если не nil).
// Если out реализует io.Writer — тело пишется в него без декодирования.
func (c *Client) do(req *http.Request, out any) (*http.Response, error) {
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return resp, fmt.Errorf("npd: read body: %w", err)
	}

	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		apiErr := &APIError{StatusCode: resp.StatusCode, Body: data}
		_ = json.Unmarshal(data, apiErr) // best-effort
		return resp, apiErr
	}

	if out == nil {
		return resp, nil
	}
	if w, ok := out.(io.Writer); ok {
		_, err = w.Write(data)
		return resp, err
	}
	if len(data) == 0 {
		return resp, nil
	}
	if err := json.Unmarshal(data, out); err != nil {
		return resp, fmt.Errorf("npd: decode response: %w", err)
	}
	return resp, nil
}

// doRaw выполняет запрос и возвращает «сырое» тело ответа.
func (c *Client) doRaw(req *http.Request) ([]byte, *http.Response, error) {
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, nil, err
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, resp, fmt.Errorf("npd: read body: %w", err)
	}
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		apiErr := &APIError{StatusCode: resp.StatusCode, Body: data}
		_ = json.Unmarshal(data, apiErr)
		return data, resp, apiErr
	}
	return data, resp, nil
}
