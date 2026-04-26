SHELL := /bin/bash

GO       ?= go
PKG      ?= ./...
GOFLAGS  ?=

.PHONY: all check fmt vet build test test-race cover lint tidy mod-verify staticcheck examples login phone create cansel clean help

all: check

## check: основной набор проверок (fmt, vet, build, test)
check: fmt vet build test

## fmt: проверка форматирования (без изменений) — падает, если есть неформатированные файлы
fmt:
	@out=$$(gofmt -l . 2>&1); \
	if [ -n "$$out" ]; then \
		echo "Файлы требуют gofmt:"; echo "$$out"; exit 1; \
	fi

## fmt-fix: применить gofmt -w ко всем файлам
fmt-fix:
	gofmt -w .

## vet: go vet
vet:
	$(GO) vet $(PKG)

## build: компиляция всех пакетов и примеров
build:
	$(GO) build $(GOFLAGS) $(PKG)

## test: юнит-тесты
test:
	$(GO) test $(GOFLAGS) -count=1 $(PKG)

## test-race: тесты с детектором гонок
test-race:
	$(GO) test $(GOFLAGS) -count=1 -race $(PKG)

## cover: тесты с покрытием -> coverage.out + summary
cover:
	$(GO) test $(GOFLAGS) -count=1 -covermode=atomic -coverprofile=coverage.out $(PKG)
	$(GO) tool cover -func=coverage.out | tail -n 1

## tidy: go mod tidy и проверка отсутствия дрейфа go.mod/go.sum
tidy:
	$(GO) mod tidy
	@if ! git diff --quiet -- go.mod go.sum; then \
		echo "go.mod/go.sum изменились после go mod tidy:"; \
		git --no-pager diff -- go.mod go.sum; exit 1; \
	fi

## mod-verify: проверить целостность модулей
mod-verify:
	$(GO) mod verify

## staticcheck: запустить honnef.co/go/tools/cmd/staticcheck (если установлен)
staticcheck:
	@command -v staticcheck >/dev/null 2>&1 || { \
		echo "staticcheck не найден; установка: go install honnef.co/go/tools/cmd/staticcheck@latest"; exit 1; }
	staticcheck $(PKG)

## lint: алиас для staticcheck
lint: staticcheck

## examples: собрать все примеры
examples:
	$(GO) build $(GOFLAGS) ./example/...

## login: запустить пример входа по логину/паролю
login:
	$(GO) run $(GOFLAGS) ./example/01_login

## phone: запустить пример входа по телефону + SMS
phone:
	$(GO) run $(GOFLAGS) ./example/01_phone

## create: запустить пример создания чека
create:
	$(GO) run $(GOFLAGS) ./example/02_create_receipt

## cansel: запустить пример отмены чека
cansel:
	$(GO) run $(GOFLAGS) ./example/03_cansel_receipt

## clean: удалить артефакты
clean:
	rm -f coverage.out receipt_link.txt receipt.png receipt.json partner_logo.png .npd.env

## help: показать список целей
help:
	@grep -E '^## ' $(MAKEFILE_LIST) | sed -e 's/## //' | awk -F':' '{ printf "  \033[36m%-14s\033[0m %s\n", $$1, $$2 }'
