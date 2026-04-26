package npd

import (
	"context"
	"fmt"
	"net/http"
)

// ReceiptFormat — формат скачивания чека.
type ReceiptFormat string

const (
	// ReceiptFormatPrint — печатная форма чека в виде PNG-изображения.
	ReceiptFormatPrint ReceiptFormat = "print"
	// ReceiptFormatJSON — JSON-представление чека.
	ReceiptFormatJSON ReceiptFormat = "json"

	// receiptPublicBase — постоянный публичный хост для ссылок на чеки.
	// Не зависит от WithBaseURL.
	receiptPublicBase = "https://lknpd.nalog.ru"
)

// ReceiptLink конструирует публичный URL чека в формате print (PNG).
// URL строится локально из ИНН и UUID — HTTP-запрос не выполняется,
// если inn передан явно.
//
// Если inn пустой — ИНН берётся из уже загруженного профиля или
// подгружается через FetchProfile.
//
// Результат: https://lknpd.nalog.ru/api/v1/receipt/{inn}/{uuid}/print
func (c *Client) ReceiptLink(ctx context.Context, receiptUUID, inn string) (string, error) {
	if receiptUUID == "" {
		return "", fmt.Errorf("npd: receiptUUID is required")
	}
	if inn == "" {
		var err error
		inn, err = c.resolveINN(ctx)
		if err != nil {
			return "", err
		}
	}
	return fmt.Sprintf("%s/api/v1/receipt/%s/%s/print", receiptPublicBase, inn, receiptUUID), nil
}

// downloadReceipt скачивает чек в указанном формате и возвращает «сырое»
// тело ответа. Для ReceiptFormatPrint это PNG-изображение,
// для ReceiptFormatJSON — JSON-документ.
func (c *Client) downloadReceipt(ctx context.Context, receiptUUID, inn string, format ReceiptFormat) ([]byte, error) {
	if receiptUUID == "" {
		return nil, fmt.Errorf("npd: receiptUUID is required")
	}
	if format == "" {
		format = ReceiptFormatPrint
	}
	if inn == "" {
		var err error
		inn, err = c.resolveINN(ctx)
		if err != nil {
			return nil, err
		}
	}

	path := fmt.Sprintf("v1/receipt/%s/%s/%s", inn, receiptUUID, format)
	req, err := c.newRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}
	// print-эндпоинт публичный, но если есть токен — добавим (некоторые
	// инсталляции требуют). Для других форматов авторизация обязательна.
	if format != ReceiptFormatPrint {
		if err := c.ensureAccess(ctx); err != nil {
			return nil, err
		}
	}
	c.mu.RLock()
	if c.token != nil && c.token.AccessToken != "" {
		req.Header.Set("Authorization", "Bearer "+c.token.AccessToken)
	}
	c.mu.RUnlock()

	data, _, err := c.doRaw(req)
	if err != nil {
		return nil, err
	}
	return data, nil
}

// DownloadReceiptPrint — удобная обёртка: скачивает печатную форму чека
// (PNG-изображение) в виде []byte.
func (c *Client) DownloadReceiptPrint(ctx context.Context, receiptUUID string) ([]byte, error) {
	return c.downloadReceipt(ctx, receiptUUID, "", ReceiptFormatPrint)
}
