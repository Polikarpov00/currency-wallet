# gw-exchanger

gRPC-сервис курсов валют. Хранит курсы в PostgreSQL и отдаёт их сервису `gw-currency-wallet`.

Курсы хранятся относительно USD: `rate` — сколько единиц валюты дают за 1 USD.
Курс пары считается как `rate[to] / rate[from]`.

Поддерживаемые валюты: USD, EUR, RUB.

## gRPC API

Контракт: [proto-exchange/exchange/exchange.proto](../proto-exchange/exchange/exchange.proto)

| Метод | Описание |
|-------|----------|
| `GetExchangeRates` | Курсы всех валют к USD |
| `GetExchangeRateForCurrency` | Курс для пары `from_currency` → `to_currency` |

Коды ошибок:

| Код | Когда |
|-----|-------|
| `InvalidArgument` | не указана одна из валют |
| `NotFound` | валюты нет в базе |
| `Internal` | ошибка базы данных |

## Конфигурация

Настройки берутся из переменных окружения. Для локального запуска их можно положить в файл и передать флагом `-c config.env`.

| Переменная | По умолчанию | Описание |
|------------|--------------|----------|
| `LOG_LEVEL` | `info` | `debug` / `info` / `warn` / `error` |
| `GRPC_PORT` | `50051` | порт gRPC-сервера |
| `DB_HOST` | `localhost` | хост PostgreSQL |
| `DB_PORT` | `5432` | порт PostgreSQL |
| `DB_USER` | `postgres` | пользователь |
| `DB_PASSWORD` | `postgres` | пароль |
| `DB_NAME` | `exchanger` | имя базы |
| `DB_SSLMODE` | `disable` | режим SSL |

## Запуск

### В Docker (из папки `task/`)

```bash
docker compose up -d --build
```

Миграции применяются автоматически сервисом `exchanger-migrate`.

### Локально

Нужны Go 1.27+, [golang-migrate](https://github.com/golang-migrate/migrate) и запущенный Postgres (`docker compose up -d postgres` из `task/`).

```bash
make migrate-up   # применить миграции
make run          # запустить с config.env
```

Остальные команды: `make build` (бинарник в `bin/`), `make migrate-down` (откатить последнюю миграцию).

## Проверка

Сервер поддерживает gRPC reflection, поэтому `grpcurl` работает без `.proto`-файла:

```bash
grpcurl -plaintext localhost:50051 list
grpcurl -plaintext localhost:50051 exchange.ExchangeService/GetExchangeRates
grpcurl -plaintext -d '{"from_currency":"USD","to_currency":"EUR"}' \
  localhost:50051 exchange.ExchangeService/GetExchangeRateForCurrency
```

## Структура

```
cmd/                   точка входа, graceful shutdown
internal/config        загрузка конфигурации
internal/grpcserver    gRPC-обработчики
internal/storages      интерфейс хранилища и модели
  └── postgres/        реализация на pgx
migrations/            SQL-миграции
pkg/logger             slog-логгер (JSON)
```