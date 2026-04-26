// Сохраняется три артефакта:
//
//	receipt_link.txt   — публичная ссылка на чек
//	 receipt.png        — печатная форма чека (PNG), скачанная как []byte
//	receipt.json       — JSON-структура CreateReceiptResponse, вернувшаяся от API
//
// Токены и DeviceID берутся из переменных окружения; если их там нет —
// дополнительно читается файл .npd.env, созданный примерами 01_login /
// 01_phone.
//
// Запуск:
//
//	go run ./example/02_create_receipt -name "Услуга" -amount 50.00
package main

import (
	"bufio"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"

	"github.com/shopspring/decimal"

	"github.com/tolikproh/npd"
	"github.com/tolikproh/npd/example/internal/envfile"
)

func main() {
	name := flag.String("name", "Авансовый платёж за услуги по обработке данных в сервисе PTDept", "название услуги")
	amount := flag.String("amount", "10.00", "сумма за единицу")
	qty := flag.Int64("qty", 1, "количество")
	tz := flag.String("tz", "Europe/Moscow", "часовой пояс")
	linkFile := flag.String("link-file", "receipt_link.txt", "куда сохранить ссылку на чек")
	pngFile := flag.String("png-file", "receipt.png", "куда сохранить печатную форму чека")
	jsonFile := flag.String("json-file", "receipt.json", "куда сохранить JSON-ответ API")
	envPath := flag.String("env-file", envfile.DefaultPath, "путь к файлу с сохранёнными токенами")
	flag.Parse()

	// Если соответствующий флаг не был передан, спрашиваем значение в терминале.
	set := flagsSet()
	rd := bufio.NewReader(os.Stdin)
	if !set["name"] {
		*name = promptString(rd, "Название услуги", *name)
	}
	if !set["amount"] {
		*amount = promptString(rd, "Сумма за единицу", *amount)
	}
	if !set["qty"] {
		*qty = promptInt64(rd, "Количество", *qty)
	}

	if err := envfile.Load(*envPath); err != nil {
		log.Fatalf("load env-file: %v", err)
	}

	ctx := context.Background()

	c := npd.NewClient(
		npd.WithTimezone(*tz),
		npd.LoadFromEnv(""),
	)
	if c.Token() == nil {
		log.Fatal("нет токенов: запустите сначала ./example/01_login или ./example/01_phone")
	}

	amt, err := decimal.NewFromString(*amount)
	if err != nil {
		log.Fatalf("amount: %v", err)
	}

	created, err := c.CreateReceipt(ctx, &npd.CreateReceiptRequest{
		PaymentType: npd.PaymentCash,
		Client:      &npd.ReceiptClient{IncomeType: npd.FromIndividual},
		Services: []*npd.ServiceItem{
			{Name: *name, Amount: amt, Quantity: *qty},
		},
	})
	if err != nil {
		log.Fatalf("create receipt: %v", err)
	}

	fmt.Printf("Чек создан. ReceiptUUID: %s\n", created.ApprovedReceiptUUID)

	// 1) Ссылка на чек -> текстовый файл.
	link, err := c.ReceiptLink(ctx, created.ApprovedReceiptUUID, "")
	if err != nil {
		log.Fatalf("receipt link: %v", err)
	}
	if err := os.WriteFile(*linkFile, []byte(link+"\n"), 0o644); err != nil {
		log.Fatalf("save link: %v", err)
	}
	fmt.Printf("  Ссылка сохранена в %s: %s\n", *linkFile, link)

	// 2) Печатная форма чека (PNG) -> файл.
	data, err := c.DownloadReceiptPrint(ctx, created.ApprovedReceiptUUID)
	if err != nil {
		log.Fatalf("download receipt: %v", err)
	}
	if err := os.WriteFile(*pngFile, data, 0o644); err != nil {
		log.Fatalf("save receipt: %v", err)
	}
	fmt.Printf("  Печатная форма сохранена в %s (%d байт)\n", *pngFile, len(data))

	// 3) JSON-ответ от API -> файл.
	jsonData, err := json.MarshalIndent(created, "", "  ")
	if err != nil {
		log.Fatalf("marshal json: %v", err)
	}
	if err := os.WriteFile(*jsonFile, append(jsonData, '\n'), 0o644); err != nil {
		log.Fatalf("save json: %v", err)
	}
	fmt.Printf("  JSON ответа сохранён в %s (%d байт)\n", *jsonFile, len(jsonData))

}

// flagsSet возвращает множество имён флагов, явно переданных в командной строке.
func flagsSet() map[string]bool {
	set := map[string]bool{}
	flag.Visit(func(f *flag.Flag) { set[f.Name] = true })
	return set
}

// promptString запрашивает строку у пользователя; пустой ввод оставляет def.
func promptString(rd *bufio.Reader, label, def string) string {
	fmt.Printf("%s [%s]: ", label, def)
	s, err := rd.ReadString('\n')
	if err != nil {
		return def
	}
	s = strings.TrimRight(s, "\r\n")
	if strings.TrimSpace(s) == "" {
		return def
	}
	return s
}

// promptInt64 запрашивает целое число; пустой/некорректный ввод оставляет def.
func promptInt64(rd *bufio.Reader, label string, def int64) int64 {
	for {
		fmt.Printf("%s [%d]: ", label, def)
		s, err := rd.ReadString('\n')
		if err != nil {
			return def
		}
		s = strings.TrimSpace(s)
		if s == "" {
			return def
		}
		v, err := strconv.ParseInt(s, 10, 64)
		if err != nil {
			fmt.Println("  не число, попробуйте ещё раз")
			continue
		}
		return v
	}
}
