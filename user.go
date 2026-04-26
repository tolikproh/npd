package npd

import (
	"context"
	"net/http"
)

// FetchProfile получает профиль текущего пользователя и сохраняет его
// внутри Token (для последующего получения ИНН и т.д.).
//
// Эндпоинт: GET /api/v1/user
func (c *Client) FetchProfile(ctx context.Context) (*Profile, error) {
	req, err := c.authedRequest(ctx, http.MethodGet, "v1/user", nil)
	if err != nil {
		return nil, err
	}
	p := new(Profile)
	if _, err := c.do(req, p); err != nil {
		return nil, err
	}
	c.mu.Lock()
	if c.token != nil {
		c.token.Profile = p
	}
	c.mu.Unlock()
	return p, nil
}

// INN возвращает ИНН текущего пользователя (если профиль уже загружен).
func (c *Client) INN() string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	if c.token == nil || c.token.Profile == nil {
		return ""
	}
	return c.token.Profile.Inn
}

// resolveINN возвращает ИНН, при необходимости подгружая профиль.
func (c *Client) resolveINN(ctx context.Context) (string, error) {
	if inn := c.INN(); inn != "" {
		return inn, nil
	}
	p, err := c.FetchProfile(ctx)
	if err != nil {
		return "", err
	}
	if p.Inn == "" {
		return "", ErrNoINN
	}
	return p.Inn, nil
}
