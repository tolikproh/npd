package npd

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"github.com/shopspring/decimal"
)

// Receipt — элемент списка чеков (GET /api/v1/incomes).
type Receipt struct {
	ApprovedReceiptUUID string                   `json:"approvedReceiptUuid"`
	Name                string                   `json:"name"`
	Services            []ReceiptServiceItem     `json:"services"`
	OperationTime       time.Time                `json:"operationTime"`
	RequestTime         time.Time                `json:"requestTime"`
	RegisterTime        time.Time                `json:"registerTime"`
	TaxPeriodID         int                      `json:"taxPeriodId"`
	PaymentType         PaymentType              `json:"paymentType"`
	IncomeType          IncomeType               `json:"incomeType"`
	PartnerCode         *string                  `json:"partnerCode"`
	TotalAmount         decimal.Decimal          `json:"totalAmount"`
	CancellationInfo    *ReceiptCancellationInfo `json:"cancellationInfo"`
	SourceDeviceID      *string                  `json:"sourceDeviceId"`
	ClientInn           *string                  `json:"clientInn"`
	ClientDisplayName   *string                  `json:"clientDisplayName"`
	PartnerDisplayName  *string                  `json:"partnerDisplayName"`
	PartnerLogo         []byte                   `json:"partnerLogo"`
	PartnerInn          *string                  `json:"partnerInn"`
	Inn                 string                   `json:"inn"`
	Profession          string                   `json:"profession"`
	Description         []any                    `json:"description"`
	InvoiceID           *string                  `json:"invoiceId"`
}

// ReceiptsSort — допустимые значения для параметра sortBy в /v1/incomes.
type ReceiptsSort string

const (
	SortOperationTimeDesc ReceiptsSort = "operation_time:desc"
	SortOperationTimeAsc  ReceiptsSort = "operation_time:asc"
	SortRegisterTimeDesc  ReceiptsSort = "register_time:desc"
	SortRegisterTimeAsc   ReceiptsSort = "register_time:asc"
)

// ListReceiptsRequest — параметры запроса списка чеков.
//
// From и To задают диапазон по operationTime; пустое From/To означает
// "не передавать параметр".
type ListReceiptsRequest struct {
	From   time.Time
	To     time.Time
	Offset int
	Limit  int
	SortBy ReceiptsSort
}

// ListReceiptsResponse — ответ API со списком чеков и информацией о пагинации.
type ListReceiptsResponse struct {
	Content       []*Receipt `json:"content"`
	HasMore       bool       `json:"hasMore"`
	CurrentOffset int        `json:"currentOffset"`
	CurrentLimit  int        `json:"currentLimit"`
}

// ListReceipts возвращает список чеков пользователя за указанный период.
//
// Эндпоинт: GET /api/v1/incomes
func (c *Client) ListReceipts(ctx context.Context, params *ListReceiptsRequest) (*ListReceiptsResponse, error) {
	if params == nil {
		params = &ListReceiptsRequest{}
	}

	q := url.Values{}
	if !params.From.IsZero() {
		q.Set("from", formatIncomeTime(params.From, c.timezone))
	}
	if !params.To.IsZero() {
		q.Set("to", formatIncomeTime(params.To, c.timezone))
	}
	q.Set("offset", strconv.Itoa(params.Offset))
	limit := params.Limit
	if limit <= 0 {
		limit = 10
	}
	q.Set("limit", strconv.Itoa(limit))
	sortBy := params.SortBy
	if sortBy == "" {
		sortBy = SortOperationTimeDesc
	}
	q.Set("sortBy", string(sortBy))

	req, err := c.authedRequest(ctx, http.MethodGet, "v1/incomes?"+q.Encode(), nil)
	if err != nil {
		return nil, err
	}
	out := new(ListReceiptsResponse)
	if _, err := c.do(req, out); err != nil {
		return nil, err
	}
	return out, nil
}

// formatIncomeTime форматирует время в виде, который ожидает /v1/incomes:
// "2026-03-01T00:00:00.478+03:00".
func formatIncomeTime(t time.Time, loc *time.Location) string {
	if loc == nil {
		loc = time.Local
	}
	t = t.In(loc)
	_, off := t.Zone()
	sign := "+"
	if off < 0 {
		sign = "-"
		off = -off
	}
	return fmt.Sprintf("%s.%03d%s%02d:%02d",
		t.Format("2006-01-02T15:04:05"),
		t.Nanosecond()/int(time.Millisecond),
		sign, off/3600, (off%3600)/60,
	)
}
