package npd

import (
	"os"
	"time"
)

// Имена переменных окружения, в которые сохраняются данные авторизации
// при использовании EnvPersist. Префикс задаётся через WithEnvPersist.
const (
	EnvKeyAccessToken     = "ACCESS_TOKEN"
	EnvKeyAccessExpireIn  = "ACCESS_TOKEN_EXPIRE_IN"
	EnvKeyRefreshToken    = "REFRESH_TOKEN"
	EnvKeyRefreshExpireIn = "REFRESH_TOKEN_EXPIRE_IN"
	EnvKeyDeviceID        = "DEVICE_ID"
	DefaultEnvPrefix      = "NPD_"
	envTimeFormat         = time.RFC3339
)

// envPersister отвечает за запись/чтение данных авторизации
// в переменные окружения процесса.
type envPersister struct {
	prefix  string
	enabled bool
}

func (p *envPersister) key(suffix string) string { return p.prefix + suffix }

// WithEnvPersist включает автоматическую запись токенов и DeviceID в
// переменные окружения процесса при каждой успешной авторизации/рефреше.
// prefix добавляется к именам переменных (по умолчанию "NPD_").
//
// Создаются переменные:
//
//	<prefix>ACCESS_TOKEN
//	<prefix>ACCESS_TOKEN_EXPIRE_IN  (RFC3339)
//	<prefix>REFRESH_TOKEN
//	<prefix>REFRESH_TOKEN_EXPIRE_IN (RFC3339)
//	<prefix>DEVICE_ID
//
// Передайте пустой prefix, чтобы использовать дефолт ("NPD_").
func WithEnvPersist(prefix string) Option {
	if prefix == "" {
		prefix = DefaultEnvPrefix
	}
	return func(c *Client) {
		c.env = &envPersister{prefix: prefix, enabled: true}
	}
}

// WithoutEnvPersist выключает запись в переменные окружения
// (например, если она была включена в дефолтах вашего конструктора).
func WithoutEnvPersist() Option {
	return func(c *Client) { c.env = nil }
}

// LoadFromEnv создаёт Option, восстанавливающий Client из переменных
// окружения, ранее сохранённых через WithEnvPersist. Если в окружении
// ничего нет — опция ничего не делает.
func LoadFromEnv(prefix string) Option {
	if prefix == "" {
		prefix = DefaultEnvPrefix
	}
	return func(c *Client) {
		deviceID := os.Getenv(prefix + EnvKeyDeviceID)
		if deviceID != "" {
			c.device = NewDeviceInfo(deviceID)
		}
		access := os.Getenv(prefix + EnvKeyAccessToken)
		refresh := os.Getenv(prefix + EnvKeyRefreshToken)
		if access == "" && refresh == "" {
			return
		}
		tok := &Token{
			AccessToken:  access,
			RefreshToken: refresh,
		}
		if v := os.Getenv(prefix + EnvKeyAccessExpireIn); v != "" {
			if t, err := time.Parse(envTimeFormat, v); err == nil {
				tok.TokenExpireIn = t
			}
		}
		if v := os.Getenv(prefix + EnvKeyRefreshExpireIn); v != "" {
			if t, err := time.Parse(envTimeFormat, v); err == nil {
				tok.RefreshTokenExpiresIn = t
			}
		}
		c.token = tok
	}
}

// persistEnv записывает текущие токены и DeviceID в переменные окружения,
// если включён envPersister. Должен вызываться при удерживаемом c.mu (write lock)
// или с уже захваченным состоянием — поэтому работает по копиям.
func (c *Client) persistEnv() {
	c.mu.RLock()
	env := c.env
	if env == nil || !env.enabled {
		c.mu.RUnlock()
		return
	}
	var (
		access, refresh, deviceID string
		accessExp, refreshExp     time.Time
	)
	if c.token != nil {
		access = c.token.AccessToken
		refresh = c.token.RefreshToken
		accessExp = c.token.TokenExpireIn
		refreshExp = c.token.RefreshTokenExpiresIn
	}
	if c.device != nil {
		deviceID = c.device.SourceDeviceID
	}
	c.mu.RUnlock()

	setEnv(env.key(EnvKeyAccessToken), access)
	setEnv(env.key(EnvKeyRefreshToken), refresh)
	setEnv(env.key(EnvKeyDeviceID), deviceID)
	setEnvTime(env.key(EnvKeyAccessExpireIn), accessExp)
	setEnvTime(env.key(EnvKeyRefreshExpireIn), refreshExp)
}

func setEnv(key, value string) {
	if value == "" {
		return
	}
	_ = os.Setenv(key, value)
}

func setEnvTime(key string, t time.Time) {
	if t.IsZero() {
		return
	}
	_ = os.Setenv(key, t.UTC().Format(envTimeFormat))
}
