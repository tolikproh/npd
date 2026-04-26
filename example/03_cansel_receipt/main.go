// Пример 03: отзыв (отмена) ранее созданного чека по его UUID.
// Токены подхватываются из переменных окружения / файла .npd.env,
// заполненных примерами 01_login или 01_phone.
//
// Запуск:
//
//	go run ./example/03_cansel_receipt -uuid 2002as7qd9
//	go run ./example/03_cansel_receipt -uuid 2002as7qd9 -reason refund
package main

import (
	"bufio"
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/tolikproh/npd"
	"github.com/tolikproh/npd/example/internal/envfile"
)

func main() {
	uuid := flag.String("uuid", "", "UUID чека (approvedReceiptUuid)")
	reason := flag.String("reason", "mistake", "причина: mistake | refund")
	tz := flag.String("tz", "Europe/Moscow", "часовой пояс")
	envPath := flag.String("env-file", envfile.DefaultPath, "путь к файлу с сохранёнными токенами")
	flag.Parse()

	if *uuid == "" && flag.NArg() > 0 {
		*uuid = flag.Arg(0)
	}

	// Если флаги не были переданы — спрашиваем значения в терминале.
	set := map[string]bool{}
	flag.Visit(func(f *flag.Flag) { set[f.Name] = true })
	rd := bufio.NewReader(os.Stdin)
	if *uuid == "" {
		*uuid = promptString(rd, "UUID чека", "")
	}
	if !set["reason"] {
		*reason = promptChoice(rd, "Причина", *reason, []string{"mistake", "refund"})
	}

	if *uuid == "" {
		log.Fatal("требуется UUID чека: -uuid <uuid> или первым аргументом")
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

	var (
		resp *npd.CancelReceiptResponse
		err  error
	)
	switch *reason {
	case "", "mistake":
		resp, err = c.CancelReceiptMistake(ctx, *uuid)
	case "refund":
		resp, err = c.CancelReceiptRefund(ctx, *uuid)
	default:
		log.Fatalf("неизвестная причина %q: допустимы mistake | refund", *reason)
	}
	if err != nil {
		log.Fatalf("cancel receipt: %v", err)
	}

	fmt.Printf("Чек %s отменён.\n", resp.ApprovedReceiptUUID)
	fmt.Printf("  Причина:         %s\n", resp.CancellationInfo.Comment)
	fmt.Printf("  Время отмены:    %s\n", resp.CancellationInfo.OperationTime.Format("2006-01-02 15:04:05 MST"))
	fmt.Printf("  Зарегистрирован: %s\n", resp.CancellationInfo.RegisterTime.Format("2006-01-02 15:04:05 MST"))
	fmt.Printf("  Сумма:           %s\n", resp.TotalAmount)
}

// promptString запрашивает строку у пользователя; пустой ввод оставляет def.
func promptString(rd *bufio.Reader, label, def string) string {
	if def != "" {
		fmt.Printf("%s [%s]: ", label, def)
	} else {
		fmt.Printf("%s: ", label)
	}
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

// promptChoice запрашивает значение из заданного набора допустимых вариантов.
func promptChoice(rd *bufio.Reader, label, def string, choices []string) string {
	for {
		fmt.Printf("%s (%s) [%s]: ", label, strings.Join(choices, "|"), def)
		s, err := rd.ReadString('\n')
		if err != nil {
			return def
		}
		s = strings.TrimSpace(s)
		if s == "" {
			return def
		}
		for _, c := range choices {
			if c == s {
				return s
			}
		}
		fmt.Println("  допустимы:", strings.Join(choices, ", "))
	}
}
