package npd

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/shopspring/decimal"
)

// IncomeType — тип источника дохода (от кого получены деньги).
type IncomeType string

const (
	FromIndividual    IncomeType = "FROM_INDIVIDUAL"
	FromLegalEntity   IncomeType = "FROM_LEGAL_ENTITY"
	FromForeignAgency IncomeType = "FROM_FOREIGN_AGENCY"
)

// PaymentType — способ оплаты.
type PaymentType string

const (
	PaymentCash    PaymentType = "CASH"
	PaymentAccount PaymentType = "ACCOUNT"
)

// CancelComment — допустимые причины аннулирования чека.
type CancelComment string

const (
	CancelMistake CancelComment = "Чек сформирован ошибочно"
	CancelRefund  CancelComment = "Возврат средств"
)

// ServiceItem — позиция в чеке.
type ServiceItem struct {
	Name     string          `json:"name"`
	Amount   decimal.Decimal `json:"amount"`
	Quantity int64           `json:"quantity"`
}

// ReceiptClient — данные клиента (плательщика) в чеке.
type ReceiptClient struct {
	ContactPhone string     `json:"contactPhone,omitempty"`
	DisplayName  string     `json:"displayName,omitempty"`
	IncomeType   IncomeType `json:"incomeType"`
	Inn          string     `json:"inn,omitempty"`
}

// CreateReceiptRequest — параметры создания чека.
type CreateReceiptRequest struct {
	PaymentType                     PaymentType    `json:"paymentType"`
	Client                          *ReceiptClient `json:"client"`
	RequestTime                     time.Time      `json:"requestTime"`
	OperationTime                   time.Time      `json:"operationTime"`
	Services                        []*ServiceItem `json:"services"`
	TotalAmount                     string         `json:"totalAmount"`
	IgnoreMaxTotalIncomeRestriction bool           `json:"ignoreMaxTotalIncomeRestriction"`
}

// ReceiptServiceItem — позиция в ответе API при создании/отмене чека.
type ReceiptServiceItem struct {
	Name          string          `json:"name"`
	Quantity      int64           `json:"quantity"`
	ServiceNumber int             `json:"serviceNumber"`
	Amount        decimal.Decimal `json:"amount"`
}

// ReceiptCancellationInfo — информация об отмене чека (если был отменён).
type ReceiptCancellationInfo struct {
	OperationTime time.Time     `json:"operationTime"`
	RegisterTime  time.Time     `json:"registerTime"`
	TaxPeriodID   int           `json:"taxPeriodId"`
	Comment       CancelComment `json:"comment"`
}

// CreateReceiptResponse — ответ API при создании чека.
type CreateReceiptResponse struct {
	ApprovedReceiptUUID string `json:"approvedReceiptUuid"`
}

// CreateReceipt создаёт новый чек.
//
// Эндпоинт: POST /api/v1/income
func (c *Client) CreateReceipt(ctx context.Context, r *CreateReceiptRequest) (*CreateReceiptResponse, error) {
	if r == nil {
		return nil, errors.New("npd: nil CreateReceiptRequest")
	}
	if r.Client == nil {
		return nil, errors.New("npd: receipt client is required")
	}
	if r.PaymentType == "" {
		r.PaymentType = PaymentCash
	}
	if err := validateReceipt(r); err != nil {
		return nil, err
	}

	total := decimal.NewFromInt(0)
	for _, s := range r.Services {
		total = total.Add(s.Amount.Mul(decimal.NewFromInt(s.Quantity)))
	}
	r.TotalAmount = total.String()

	now := time.Now().In(c.timezone).Truncate(time.Millisecond)
	r.RequestTime = now
	if r.OperationTime.IsZero() {
		r.OperationTime = now
	} else {
		r.OperationTime = r.OperationTime.In(c.timezone).Truncate(time.Millisecond)
	}

	req, err := c.authedRequest(ctx, http.MethodPost, "v1/income", r)
	if err != nil {
		return nil, err
	}
	out := new(CreateReceiptResponse)
	if _, err := c.do(req, out); err != nil {
		return nil, err
	}
	return out, nil
}

func validateReceipt(r *CreateReceiptRequest) error {
	if len(r.Services) == 0 {
		return errors.New("npd: services cannot be empty")
	}
	for i, s := range r.Services {
		if s.Name == "" {
			return fmt.Errorf("npd: services[%d].Name is empty", i)
		}
		if s.Quantity <= 0 {
			return fmt.Errorf("npd: services[%d].Quantity must be > 0", i)
		}
		if s.Amount.LessThanOrEqual(decimal.NewFromInt(0)) {
			return fmt.Errorf("npd: services[%d].Amount must be > 0", i)
		}
	}
	if r.Client.IncomeType == FromLegalEntity {
		if r.Client.DisplayName == "" {
			return errors.New("npd: legal entity client requires displayName")
		}
		if r.Client.Inn == "" {
			return errors.New("npd: legal entity client requires inn")
		}
		if _, err := strconv.ParseInt(r.Client.Inn, 10, 64); err != nil {
			return errors.New("npd: client inn must contain only digits")
		}
		if l := len(r.Client.Inn); l != 10 && l != 12 {
			return errors.New("npd: client inn length must be 10 or 12")
		}
	}
	return nil
}

// CancelReceiptRequest — параметры отмены чека.
type CancelReceiptRequest struct {
	ReceiptUUID   string        `json:"receiptUuid"`
	Comment       CancelComment `json:"comment"`
	OperationTime time.Time     `json:"operationTime"`
	RequestTime   time.Time     `json:"requestTime"`
	PartnerCode   string        `json:"partnerCode,omitempty"`
}

// CancelReceiptResponse — ответ API при отмене чека.
type CancelReceiptResponse struct {
	ApprovedReceiptUUID string    `json:"approvedReceiptUuid"`
	Name                string    `json:"name"`
	OperationTime       time.Time `json:"operationTime"`
	RequestTime         time.Time `json:"requestTime"`
	PaymentType         string    `json:"paymentType"`
	PartnerCode         string    `json:"partnerCode"`
	TotalAmount         string    `json:"totalAmount"`
	CancellationInfo    struct {
		OperationTime time.Time     `json:"operationTime"`
		RegisterTime  time.Time     `json:"registerTime"`
		TaxPeriodID   int           `json:"taxPeriodId"`
		Comment       CancelComment `json:"comment"`
	} `json:"cancellationInfo"`
}

// cancelReceipt — внутренний метод выполнения отмены.
func (c *Client) cancelReceipt(ctx context.Context, r *CancelReceiptRequest) (*CancelReceiptResponse, error) {
	if r == nil || r.ReceiptUUID == "" {
		return nil, errors.New("npd: ReceiptUUID is required")
	}
	now := time.Now().In(c.timezone).Truncate(time.Millisecond)
	r.RequestTime = now
	if r.OperationTime.IsZero() {
		r.OperationTime = now
	} else {
		r.OperationTime = r.OperationTime.In(c.timezone).Truncate(time.Millisecond)
	}

	req, err := c.authedRequest(ctx, http.MethodPost, "v1/cancel", r)
	if err != nil {
		return nil, err
	}
	out := new(CancelReceiptResponse)
	if _, err := c.do(req, out); err != nil {
		return nil, err
	}
	return out, nil
}

// CancelReceiptMistake аннулирует чек с причиной «Чек сформирован ошибочно».
// Используется, когда чек был создан по ошибке.
//
// Эндпоинт: POST /api/v1/cancel
func (c *Client) CancelReceiptMistake(ctx context.Context, receiptUUID string) (*CancelReceiptResponse, error) {
	return c.cancelReceipt(ctx, &CancelReceiptRequest{
		ReceiptUUID: receiptUUID,
		Comment:     CancelMistake,
	})
}

// CancelReceiptRefund аннулирует чек с причиной «Возврат средств».
// Используется при возврате оплаты клиенту.
//
// Эндпоинт: POST /api/v1/cancel
func (c *Client) CancelReceiptRefund(ctx context.Context, receiptUUID string) (*CancelReceiptResponse, error) {
	return c.cancelReceipt(ctx, &CancelReceiptRequest{
		ReceiptUUID: receiptUUID,
		Comment:     CancelRefund,
	})
}
