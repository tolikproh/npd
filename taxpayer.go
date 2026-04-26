package npd

import (
	"context"
	"net/http"
	"time"
)

// Taxpayer — расширенные данные налогоплательщика (самозанятого) из
// GET /api/v1/taxpayer. Содержит паспортные данные, адрес, ОКТМО,
// сведения о ПФР и т.п.
type Taxpayer struct {
	DisplayName              string          `json:"displayName"`
	Email                    string          `json:"email"`
	Phone                    string          `json:"phone"`
	Inn                      string          `json:"inn"`
	Snils                    string          `json:"snils"`
	JobIDs                   []string        `json:"jobIds"`
	PassportSeries           string          `json:"passportSeries"`
	PassportNumber           string          `json:"passportNumber"`
	PassportIssuedDate       string          `json:"passportIssuedDate"` // YYYY-MM-DD
	PassportIssuer           string          `json:"passportIssuer"`
	SpdulCode                string          `json:"spdulCode"`
	Birthday                 string          `json:"birthday"` // YYYY-MM-DD
	Address                  string          `json:"address"`
	BirthdayAddress          string          `json:"birthdayAddress"`
	Sex                      string          `json:"sex"`
	AvatarExists             bool            `json:"avatarExists"`
	RegistrationOktmoCode    string          `json:"registrationOktmoCode"`
	RegistrationOktmoName    string          `json:"registrationOktmoName"`
	Oktmo                    *OktmoInfo      `json:"oktmo"`
	AuthorityName            string          `json:"authorityName"`
	AuthorityCode            string          `json:"authorityCode"`
	LegalRegistrationDate    *time.Time      `json:"legalRegistrationDate"`
	FirstReceiptRegisterTime *time.Time      `json:"firstReceiptRegisterTime"`
	FirstReceiptCancelTime   *time.Time      `json:"firstReceiptCancelTime"`
	PfrInfo                  *PfrInfo        `json:"pfrInfo"`
	InBlackList              bool            `json:"inBlackList"`
	Restrictions             []any           `json:"restrictions"`
	TempRegDate              *time.Time      `json:"tempRegDate"`
	SpecialTaxModeInfo       *SpecialTaxMode `json:"specialTaxModeInfo"`
}

// OktmoInfo — текущий ОКТМО самозанятого с информацией о возможной смене.
type OktmoInfo struct {
	Code                  string     `json:"code"`
	Name                  string     `json:"name"`
	LastChangeDate        *time.Time `json:"lastChangeDate"`
	AvailableToChangeDate *time.Time `json:"availableToChangeDate"`
	AvailableToChange     bool       `json:"availableToChange"`
	NextOktmoCode         *string    `json:"nextOktmoCode"`
	NextOktmoName         *string    `json:"nextOktmoName"`
	NextOktmoFromCode     *string    `json:"nextOktmoFromCode"`
}

// PfrInfo — данные ПФР, прикреплённые к налогоплательщику.
type PfrInfo struct {
	Regnum *string `json:"regnum"`
}

// SpecialTaxMode — статусы специального налогового режима.
type SpecialTaxMode struct {
	Statuses []any      `json:"statuses"`
	DeadLine *time.Time `json:"deadLine"`
}

// FetchTaxpayer возвращает расширенный профиль налогоплательщика.
//
// Эндпоинт: GET /api/v1/taxpayer
func (c *Client) FetchTaxpayer(ctx context.Context) (*Taxpayer, error) {
	req, err := c.authedRequest(ctx, http.MethodGet, "v1/taxpayer", nil)
	if err != nil {
		return nil, err
	}
	t := new(Taxpayer)
	if _, err := c.do(req, t); err != nil {
		return nil, err
	}
	return t, nil
}
