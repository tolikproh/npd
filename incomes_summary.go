package npd

import (
	"context"
	"net/http"

	"github.com/shopspring/decimal"
)

// IncomesSummary — агрегированная статистика по чекам (доходам).
//
// Эндпоинт: GET /api/v1/incomes/summary
type IncomesSummary struct {
	TotalReceipts         int64           `json:"totalReceipts"`
	TotalCanceledReceipts int64           `json:"totalCanceledReceipts"`
	TotalAmount           decimal.Decimal `json:"totalAmount"`
	TotalCanceledAmount   decimal.Decimal `json:"totalCanceledAmount"`
	TotalTaxes            decimal.Decimal `json:"totalTaxes"`
	TotalCanceledTaxes    decimal.Decimal `json:"totalCanceledTaxes"`
	UsedTaxDeduction      decimal.Decimal `json:"usedTaxDeduction"`
	CanceledTaxDeduction  decimal.Decimal `json:"canceledTaxDeduction"`
	TotalTaxesToPay       decimal.Decimal `json:"totalTaxesToPay"`
}

// FetchIncomesSummary возвращает агрегированную статистику по доходам
// (количество и сумма чеков, налоги, использованный налоговый вычет и т.п.).
func (c *Client) FetchIncomesSummary(ctx context.Context) (*IncomesSummary, error) {
	req, err := c.authedRequest(ctx, http.MethodGet, "v1/incomes/summary", nil)
	if err != nil {
		return nil, err
	}
	s := new(IncomesSummary)
	if _, err := c.do(req, s); err != nil {
		return nil, err
	}
	return s, nil
}
