# Кошелёк с обменом валют — 4 микросервиса на Go

Выпускной проект: REST-кошелёк с регистрацией, балансом в трёх валютах и обменом по курсам из отдельного gRPC-сервиса. Все операции кошелька публикуются в Kafka; два независимых потребителя сохраняют крупные переводы в MongoDB и собирают метрики в ClickHouse.

## Архитектура

```
                  HTTP :8080                       gRPC :50051
  клиент ───────────────────► gw-currency-wallet ───────────────► gw-exchanger
  (curl, Swagger)               │      │                              │
                                │      │                              ▼
                                │      ▼                        Postgres (exchanger)
                                │   Postgres (wallet)
                                │
                                ▼  событие о каждой операции
                        Kafka: wallet.events (3 партиции)
                         │                         │
            group gw-notification         group gw-analytics
                         ▼                         ▼
                 gw-notification             gw-analytics ◄─── HTTP :8082 (метрики)
                         │                         │
                         ▼                         ▼
          MongoDB (суммы ≥ 30 000)        ClickHouse (все события)
```

| Сервис | Что делает | Технологии | Порт |
|--------|------------|------------|------|
| [gw-exchanger](gw-exchanger/README.md) | хранит курсы валют, отдаёт по gRPC | gRPC, pgx | 50051 |
| [gw-currency-wallet](gw-currency-wallet/README.md) | регистрация, JWT, баланс, пополнение, вывод, обмен | Gin, JWT, pgx, gRPC-клиент, Kafka-продюсер, Swagger | 8080 |
| [gw-notification](gw-notification/README.md) | сохраняет крупные операции | Kafka-консьюмер, MongoDB | — |
| [gw-analytics](gw-analytics/README.md) | метрики: события по типам/статусам, latency, ошибки и повторы по 1м/5м/1ч/1д/1н | Kafka-консьюмер, ClickHouse, HTTP API | 8082 |
| [proto-exchange](proto-exchange/) | общий gRPC-контракт и сгенерированный код | protobuf | — |

## Быстрый старт

Нужны Docker с Compose v2, для e2e-скрипта — `curl` и `jq`.

```bash
cd task
docker compose up -d --build
docker compose ps          # все сервисы Up, *-migrate и kafka-init — Exited (0)
./scripts/e2e.sh           # сквозная проверка, в конце «ВСЁ ОК»
```

Compose сам применяет миграции (`exchanger-migrate`, `wallet-migrate`, `analytics-migrate`), создаёт топик (`kafka-init`) и запускает сервисы в правильном порядке.

Остановить: `docker compose down` (данные сохраняются в томах) или `docker compose down -v` (с удалением данных).

## Сквозной сценарий

[`scripts/e2e.sh`](scripts/e2e.sh) регистрирует нового пользователя, входит, пополняет счёт на 50 000 USD и 100 EUR, пробует вывести больше баланса, меняет 100 USD на EUR, выводит 30 000 USD. Затем проверяет:

- баланс в wallet (USD = 19 900);
- в MongoDB появились 2 крупные операции этого пользователя;
- в ClickHouse 5 событий с верной разбивкой по типам/статусам;
- `gw-analytics` отдаёт latency.

Вручную:

| Что посмотреть | Как |
|----------------|-----|
| Swagger wallet | http://localhost:8080/swagger/index.html |
| курсы в exchanger | `grpcurl -plaintext localhost:50051 exchange.ExchangeService/GetExchangeRates` |
| крупные переводы | `docker compose exec mongo mongosh notification --eval 'db.large_transfers.find()'` |
| метрики | `curl -s 'localhost:8082/api/v1/stats/events?period=1h' \| jq` |
| события в Kafka | `docker compose exec kafka /opt/kafka/bin/kafka-console-consumer.sh --bootstrap-server localhost:9092 --topic wallet.events --from-beginning` |

## Ключевые решения

- **Деньги** — `NUMERIC(20,2)` в Postgres, `Decimal128` в Mongo, `Decimal(20,2)` в ClickHouse, `shopspring/decimal` в Go. `float` нет нигде, кроме JSON-ответов.
- **Курс в proto** — `double` вместо `float` из примера ТЗ (точность).
- **Конкурентность** — вывод и обмен в транзакции с `SELECT ... FOR UPDATE`, строки блокируются в фиксированном порядке (нет deadlock).
- **Кэш курсов** в wallet — in-memory с TTL: обмен работает, даже если exchanger ненадолго недоступен.
- **Доставка событий at-least-once**: консьюмеры коммитят offset только после записи в базу; если запись не удалась после ретраев (0.5 → 1 → 2 → 4 с), сервис выходит с кодом 1, Docker перезапускает его (`restart: on-failure`), и Kafka отдаёт пачку заново.
- **Идемпотентность**: в Mongo `_id` = `event_id` (повтор → duplicate key → пропуск); в ClickHouse `ReplacingMergeTree` + чтение с `FINAL`, а сырые доставки хранятся отдельно, чтобы считать повторы.
- **Graceful shutdown** во всех сервисах (`signal.NotifyContext`), логи — `log/slog` в JSON.

## Известные ограничения

- Если Kafka недоступна в момент операции, событие теряется (операция в wallet при этом проходит). Решение — outbox-паттерн.
- Секреты (`JWT_SECRET`, пароли БД) в compose заданы для разработки; в проде — через секреты окружения.

## Разработка

Каждый сервис — отдельный Go-модуль (`github.com/Polikarpov00/<сервис>`), локально их связывает `go.work`. Сервисы не импортируют код друг друга, общий только `proto-exchange`, поэтому репозиторий легко разделить.

```bash
cd gw-currency-wallet && make test     # юнит-тесты (так же в notification и analytics)
make run                               # локальный запуск с config.env (инфраструктура — из compose)
```

Подробности по каждому сервису — в его README.

```
task/
├── docker-compose.yml
├── go.work
├── deploy/postgres/       init-скрипт: базы exchanger и wallet
├── scripts/e2e.sh         сквозная проверка
├── proto-exchange/
├── gw-exchanger/
├── gw-currency-wallet/
├── gw-notification/
└── gw-analytics/
```