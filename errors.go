package npd

import (
	"errors"
	"fmt"
	"net/http"
)

// Сентинельные ошибки библиотеки.
var (
	ErrNoAccessToken      = errors.New("npd: access token is empty, call Login* first")
	ErrAccessTokenExpired = errors.New("npd: access token is expired")
	ErrNoRefreshToken     = errors.New("npd: refresh token is empty")
	ErrNoINN              = errors.New("npd: INN is empty, call FetchProfile first or pass it explicitly")
	ErrNilContext         = errors.New("npd: context must be non-nil")
)

// APIError — структурированная ошибка от API ЛК НПД.
type APIError struct {
	StatusCode     int    `json:"-"`
	Code           string `json:"code"`
	Message        string `json:"message"`
	AdditionalInfo any    `json:"additionalInfo"`
	Body           []byte `json:"-"`
}

func (e *APIError) Error() string {
	if e.Code != "" || e.Message != "" {
		return fmt.Sprintf("npd: api error: status=%d code=%s message=%s", e.StatusCode, e.Code, e.Message)
	}
	return fmt.Sprintf("npd: api error: status=%d body=%s", e.StatusCode, string(e.Body))
}

// IsAPIStatus возвращает true, если ошибка является APIError с указанным
// HTTP-статусом.
func IsAPIStatus(err error, status int) bool {
	var ae *APIError
	if errors.As(err, &ae) {
		return ae.StatusCode == status
	}
	return false
}

// IsUnauthorized — удобный helper для 401.
func IsUnauthorized(err error) bool {
	return IsAPIStatus(err, http.StatusUnauthorized)
}
