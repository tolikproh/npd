# npd

Неофициальный Go-клиент для API сервиса **«Мой налог» / ЛК НПД** (`lknpd.nalog.ru`).

> **Внимание.** Проект не является официальным продуктом ФНС России.  
> API сервиса публично не документировано и может меняться без предупреждения.

## Содержание

- [Возможности](#возможности)
- [Установка](#установка)
- [Аутентификация](#аутентификация)
  - [Логин/пароль ЛК ФЛ](#loginpassword)
  - [Телефон + SMS](#phone--sms)
- [Работа с чеками](#работа-с-чеками)
- [Список чеков](#список-чеков)
- [Профиль и сводка доходов](#профиль-и-сводка-доходов)
- [Сохранение токенов](#сохранение-токенов)
- [Примеры](#примеры)
- [Makefile](#makefile)
- [Зависимости](#зависимости)
- [Лицензия](#лицензия)

---

## Возможности

| Метод | Эндпоинт | Описание |
|---|---|---|
| `LoginByPassword` | `POST /v1/auth/lkfl` | Вход по логину и паролю ЛК ФЛ |
| `StartPhoneLogin` | `POST /v2/auth/challenge/sms/start` | Запуск SMS-авторизации |
| `VerifyPhoneLogin` | `POST /v2/auth/challenge/sms/verify` | Подтверждение SMS-кода |
| `LoginByPhone` | — | Интерактивный SMS-флоу (обёртка) |
| `RefreshAccessToken` | `POST /v1/auth/token` | Обновление access-токена |
| `Logout` | `POST /v1/auth/esia/logout` | Завершение сеанса |
| `FetchProfile` | `GET /v1/user` | Профиль самозанятого |
| `FetchTaxpayer` | `GET /v1/taxpayer` | Расширенные данные налогоплательщика |
| `FetchIncomesSummary` | `GET /v1/incomes/summary` | Сводка доходов |
| `CreateReceipt` | `POST /v1/income` | Создание чека |
| `CancelReceiptMistake` | `POST /v1/cancel` | Аннулировать чек: «Чек сформирован ошибочно» |
| `CancelReceiptRefund` | `POST /v1/cancel` | Аннулировать чек: «Возврат средств» |
| `ReceiptLink` | — | Формирование публичной ссылки на чек |
| `DownloadReceiptPrint` | `GET /v1/receipt/{inn}/{uuid}/print` | Скачать чек в виде PNG |
| `ListReceipts` | `GET /v1/incomes` | Список чеков с пагинацией и сортировкой |

---

## Установка

```bash
go get github.com/tolikproh/npd
```

Требуется **Go 1.26+**.

---

## Аутентификация

### Login/Password

```go
ctx := context.Background()

c := npd.NewClient(npd.WithTimezone("Europe/Moscow"))

tok, err := c.LoginByPassword(ctx, "1234567890", "secret")
if err != nil {
    log.Fatal(err)
}
fmt.Println("INN:", tok.Profile.Inn)
```

### Phone + SMS

```go
res, err := c.LoginByPhone(ctx, "79991234567",
    func(ctx context.Context, ch *npd.PhoneChallenge) (string, error) {
        fmt.Print("SMS-код: ")
        var code string
        fmt.Scan(&code)
        return code, nil
    },
)
if err != nil {
    log.Fatal(err)
}

// Сохраните для последующих запусков:
deviceID := res.DeviceID
refreshToken := res.Token.RefreshToken
```

#### Повторное подключение с сохранёнными токенами

```go
c := npd.NewClient(
    npd.WithDevice(npd.NewDeviceInfo(deviceID)),
    npd.WithToken(&npd.Token{RefreshToken: refreshToken}),
    npd.WithTimezone("Europe/Moscow"),
)
```

---

## Работа с чеками

```go
import "github.com/shopspring/decimal"

created, err := c.CreateReceipt(ctx, &npd.CreateReceiptRequest{
    PaymentType: npd.PaymentCash,
    Client:      &npd.ReceiptClient{IncomeType: npd.FromIndividual},
    Services: []*npd.ServiceItem{
        {
            Name:     "Разработка ПО",
            Amount:   decimal.NewFromFloat(5000.00),
            Quantity: 1,
        },
    },
})
if err != nil {
    log.Fatal(err)
}

fmt.Println("UUID:", created.ApprovedReceiptUUID)

// Публичная ссылка на чек (формируется локально, без HTTP-запроса)
link, _ := c.ReceiptLink(ctx, created.ApprovedReceiptUUID, "")
fmt.Println("Ссылка:", link)
// https://lknpd.nalog.ru/api/v1/receipt/{inn}/{uuid}/print

// Скачать PNG-изображение чека
png, _ := c.DownloadReceiptPrint(ctx, created.ApprovedReceiptUUID)
_ = os.WriteFile("receipt.png", png, 0o644)

// Аннулировать чек: ошибочно создан
_, err = c.CancelReceiptMistake(ctx, created.ApprovedReceiptUUID)

// Аннулировать чек: возврат средств
_, err = c.CancelReceiptRefund(ctx, created.ApprovedReceiptUUID)
```

---

## Список чеков

```go
import "time"

resp, err := c.ListReceipts(ctx, &npd.ListReceiptsRequest{
    From:   time.Now().AddDate(0, -1, 0),
    To:     time.Now(),
    Offset: 0,
    Limit:  10,
    SortBy: npd.SortOperationTimeDesc,
})
if err != nil {
    log.Fatal(err)
}

for _, r := range resp.Content {
    fmt.Printf("%s  %s  %s\n",
        r.ApprovedReceiptUUID,
        r.OperationTime.Format("2006-01-02 15:04"),
        r.TotalAmount.String(),
    )
}
fmt.Println("Ещё есть:", resp.HasMore)
```

---

## Профиль и сводка доходов

```go
profile, _ := c.FetchProfile(ctx)
fmt.Println("ИНН:", profile.Inn, "Имя:", profile.DisplayName)

taxpayer, _ := c.FetchTaxpayer(ctx)
fmt.Println("Адрес:", taxpayer.Address)

summary, _ := c.FetchIncomesSummary(ctx)
fmt.Println("Доход за месяц:", summary.TotalAmount.String())
```

---

## Сохранение токенов

По умолчанию клиент автоматически сохраняет токены и DeviceID в переменные
окружения процесса с префиксом `NPD_`:

```
NPD_ACCESS_TOKEN
NPD_ACCESS_TOKEN_EXPIRE_IN
NPD_REFRESH_TOKEN
NPD_REFRESH_TOKEN_EXPIRE_IN
NPD_DEVICE_ID
```

При следующем запуске достаточно вызвать:

```go
c := npd.NewClient(npd.LoadFromEnv(""))
```

### Файл .npd.env

Примеры дополнительно сохраняют токены в файл `.npd.env` через встроенный
хелпер `example/internal/envfile`. Загрузить переменные в текущую оболочку
можно командой:

```bash
eval "$(go run ./example/01_login -export)"
```

---

## Примеры

В каталоге `example/` находятся готовые к запуску программы:

| Команда | Описание |
|---|---|
| `make login` | Вход по логину и паролю |
| `make phone` | Вход по телефону + SMS |
| `make create` | Создание чека (с интерактивным вводом) |
| `make cansel` | Отмена чека по UUID |

Запуск с флагами:

```bash
go run ./example/02_create_receipt -name "Услуга" -amount 1500.00 -qty 2
go run ./example/03_cansel_receipt -uuid 2002as7qd9 -reason refund
```

---

## Makefile

| Цель | Описание |
|---|---|
| `make check` | fmt + vet + build + test |
| `make fmt` | Проверка форматирования (без изменений) |
| `make fmt-fix` | Применить `gofmt -w` |
| `make vet` | `go vet ./...` |
| `make build` | Компиляция всех пакетов |
| `make test` | Юнит-тесты |
| `make test-race` | Тесты с детектором гонок |
| `make cover` | Тесты с покрытием → `coverage.out` |
| `make tidy` | `go mod tidy` + проверка дрейфа |
| `make lint` | `staticcheck ./...` |
| `make clean` | Удалить артефакты |

---

## Зависимости

| Пакет | Назначение |
|---|---|
| [`github.com/shopspring/decimal`](https://github.com/shopspring/decimal) | Точные суммы без float-ошибок |
| [`github.com/denisbrodbeck/machineid`](https://github.com/denisbrodbeck/machineid) | Стабильный DeviceID машины |

Стандартная библиотека Go используется для HTTP-клиента (`net/http`) — внешних HTTP-фреймворков нет.

---

## Лицензия

[MIT](LICENSE)

