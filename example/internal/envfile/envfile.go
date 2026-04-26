package envfile

// Package envfile — небольшой общий помощник для примеров: читает и
// записывает токены/DeviceID в простой .env-файл (KEY=VALUE), чтобы
// последующие примеры могли подхватить их из окружения.

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

// DefaultPath — путь к файлу с переменными окружения по умолчанию.
const DefaultPath = ".npd.env"

// Keys, которые мы переносим между примерами.
var Keys = []string{
	"NPD_ACCESS_TOKEN",
	"NPD_ACCESS_TOKEN_EXPIRE_IN",
	"NPD_REFRESH_TOKEN",
	"NPD_REFRESH_TOKEN_EXPIRE_IN",
	"NPD_DEVICE_ID",
}

// Load читает .env-файл и применяет переменные через os.Setenv.
// Существующие переменные окружения не перезаписываются.
// Отсутствие файла не считается ошибкой.
func Load(path string) error {
	if path == "" {
		path = DefaultPath
	}
	f, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	defer f.Close()

	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		eq := strings.IndexByte(line, '=')
		if eq <= 0 {
			continue
		}
		key := strings.TrimSpace(line[:eq])
		val := strings.TrimSpace(line[eq+1:])
		val = strings.Trim(val, `"`)
		if _, ok := os.LookupEnv(key); ok {
			continue
		}
		_ = os.Setenv(key, val)
	}
	return sc.Err()
}

// Save записывает текущие значения переменных из Keys в .env-файл.
func Save(path string) error {
	if path == "" {
		path = DefaultPath
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	defer f.Close()

	w := bufio.NewWriter(f)
	for _, k := range Keys {
		v := os.Getenv(k)
		if v == "" {
			continue
		}
		if _, err := fmt.Fprintf(w, "%s=%s\n", k, v); err != nil {
			return err
		}
	}
	return w.Flush()
}

// ExportLines возвращает список команд `export KEY="VALUE"` для текущих
// значений переменных из Keys, чтобы их можно было применить к родительской
// оболочке через `eval "$(go run ...)"`.
func ExportLines() []string {
	out := make([]string, 0, len(Keys))
	for _, k := range Keys {
		v, ok := os.LookupEnv(k)
		if !ok || v == "" {
			continue
		}
		out = append(out, fmt.Sprintf("export %s=%s", k, shellQuote(v)))
	}
	return out
}

// PrintExports печатает команды export в указанный io.Writer-подобный *os.File.
func PrintExports(f *os.File) {
	for _, line := range ExportLines() {
		fmt.Fprintln(f, line)
	}
}

// shellQuote оборачивает значение в одинарные кавычки, безопасно экранируя их.
func shellQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}
