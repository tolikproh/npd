// Полученные токены и DeviceID сохраняются в переменные окружения и в
// файл .npd.env, чтобы последующие примеры могли их подхватить.
//
// Запуск:
//
//	NPD_PHONE=79991234567 go run ./example/01_phone
//
// или интерактивно (телефон и код спрашиваются в терминале).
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
	exportOnly := flag.Bool("export", false, "печатать только строки `export KEY=...` в stdout (для eval \"$(...)\")")
	flag.Parse()

	ctx := context.Background()

	rd := bufio.NewReader(os.Stdin)

	phone := strings.TrimSpace(os.Getenv("NPD_PHONE"))
	if phone == "" {
		fmt.Print("Телефон (79XXXXXXXXX): ")
		s, _ := rd.ReadString('\n')
		phone = strings.TrimSpace(s)
	}

	c := npd.NewClient() // env-persist включён по умолчанию

	res, err := c.LoginByPhone(ctx, phone, func(ctx context.Context, ch *npd.PhoneChallenge) (string, error) {
		fmt.Printf("Отправлено SMS (challengeToken действует %d сек). Введите код: ", ch.ExpireIn)
		s, _ := rd.ReadString('\n')
		return strings.TrimSpace(s), nil
	})
	if err != nil {
		log.Fatalf("phone login: %v", err)
	}

	if err := envfile.Save(envfile.DefaultPath); err != nil {
		log.Fatalf("save .env: %v", err)
	}

	if *exportOnly {
		envfile.PrintExports(os.Stdout)
		fmt.Fprintln(os.Stderr, "# применить в текущей оболочке: eval \"$(go run ./example/01_phone -export ...)\"")
		return
	}

	fmt.Println("Успешный вход. Токены сохранены в переменные окружения и в файл", envfile.DefaultPath)
	fmt.Printf("  DeviceID:      %s\n", res.DeviceID)
	fmt.Printf("  AccessToken:   %s...\n", short(res.Token.AccessToken))
	fmt.Printf("  TokenExpireIn: %s\n", res.Token.TokenExpireIn.Format("2006-01-02 15:04:05 MST"))
	fmt.Printf("  RefreshToken:  %s...\n", short(res.Token.RefreshToken))

	fmt.Println()
	fmt.Println("Чтобы выставить переменные в текущей оболочке, выполните:")
	for _, line := range envfile.ExportLines() {
		fmt.Println("  " + line)
	}
	fmt.Println("Или одной командой: eval \"$(go run ./example/01_phone -export)\"")
}

func short(s string) string {
	if len(s) <= 12 {
		return s
	}
	return s[:12]
}
