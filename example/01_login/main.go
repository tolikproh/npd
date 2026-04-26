// Полученные токены сохраняются в переменные окружения процесса (через
// WithEnvPersist по умолчанию) и в файл .npd.env, чтобы последующие
// примеры (02_create_receipt, 03_cansel_receipt) могли их подхватить.
//
// Запуск:
//
//	NPD_LOGIN=1234567890 NPD_PASSWORD=secret \
//	  go run ./example/01_login
//
// или интерактивно (без переменных — будет запрошено в терминале).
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

	login := strings.TrimSpace(os.Getenv("NPD_LOGIN"))
	password := os.Getenv("NPD_PASSWORD")

	rd := bufio.NewReader(os.Stdin)
	if login == "" {
		fmt.Print("Логин (ИНН/телефон/email): ")
		s, _ := rd.ReadString('\n')
		login = strings.TrimSpace(s)
	}
	if password == "" {
		fmt.Print("Пароль: ")
		s, _ := rd.ReadString('\n')
		password = strings.TrimRight(s, "\r\n")
	}

	c := npd.NewClient() // env-persist включён по умолчанию (префикс NPD_)

	tok, err := c.LoginByPassword(ctx, login, password)
	if err != nil {
		log.Fatalf("login: %v", err)
	}

	if err := envfile.Save(envfile.DefaultPath); err != nil {
		log.Fatalf("save .env: %v", err)
	}

	// Режим -export: только команды для eval, всё прочее в stderr.
	if *exportOnly {
		envfile.PrintExports(os.Stdout)
		fmt.Fprintln(os.Stderr, "# применить в текущей оболочке: eval \"$(go run ./example/01_login -export ...)\"")
		return
	}

	fmt.Println("Успешный вход. Токены сохранены в переменные окружения и в файл", envfile.DefaultPath)
	fmt.Printf("  DeviceID:        %s\n", c.DeviceID())
	fmt.Printf("  AccessToken:     %s...\n", short(tok.AccessToken))
	fmt.Printf("  TokenExpireIn:   %s\n", tok.TokenExpireIn.Format("2006-01-02 15:04:05 MST"))
	fmt.Printf("  RefreshToken:    %s...\n", short(tok.RefreshToken))
	if tok.Profile != nil && tok.Profile.Inn != "" {
		fmt.Printf("  ИНН:             %s (%s)\n", tok.Profile.Inn, tok.Profile.DisplayName)
	}

	fmt.Println()
	fmt.Println("Чтобы выставить переменные в текущей оболочке, выполните:")
	for _, line := range envfile.ExportLines() {
		fmt.Println("  " + line)
	}
	fmt.Println("Или одной командой: eval \"$(go run ./example/01_login -export)\"")
}

func short(s string) string {
	if len(s) <= 12 {
		return s
	}
	return s[:12]
}
