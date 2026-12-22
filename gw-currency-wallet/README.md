# gw-currency-wallet

REST API кошелька: регистрация, вход по JWT, баланс в трёх валютах (USD, EUR, RUB), пополнение, вывод и обмен. Курсы берёт у `gw-exchanger` по gRPC, о каждой операции публикует событие в Kafka.

## API

Базовый путь `/api/v1`. Swagger UI: http://localhost:8080/swagger/index.html

| Метод | Путь | Авторизация | Описание |
|-------|------|-------------|----------|
| POST | `/register` | — | регистрация: `{"username","password","email"}` → 201 |
| POST | `/login` | — | вход: `{"username","password"}` → `{"token": "..."}` |
| GET | `/balance` | JWT | баланс по всем валютам |
| POST | `/wallet/deposit` | JWT | пополнение: `{"amount": 100, "currency": "USD"}` |
| POST | `/wallet/withdraw` | JWT | вывод: `{"amount": 50, "currency": "USD"}` |
| GET | `/exchange/rates` | JWT | актуальные курсы (всегда свежие из exchanger) |
| POST | `/exchange` | JWT | обмен: `{"from_currency": "USD", "to_currency": "EUR", "amount": 100}` |

JWT передаётся заголовком `Authorization: Bearer <token>`.

Коды ошибок:

| Код | Когда |
|-----|-------|
| 400 | неверное тело запроса, пользователь уже существует, недостаточно средств, неизвестная валюта, сумма ≤ 0 |
| 401 | нет токена, токен истёк или неверный, неверный логин/пароль |
| 500 | ошибка базы; `/exchange/rates` — exchanger недоступен |
| 503 | `/exchange` — exchanger недоступен и курса нет в кэше |

## Как устроено

- **Деньги** — `NUMERIC(20,2)` в Postgres и `shopspring/decimal` в Go, без `float`. В JSON-ответах — числа.
- **Пароли** — bcrypt. **Токен** — JWT HS256, `sub` = id пользователя, срок жизни `JWT_TTL`.
- **Конкурентность** — вывод и обмен выполняются в транзакции с `SELECT ... FOR UPDATE`; при обмене обе строки блокируются в фиксированном порядке, чтобы встречные обмены не давали deadlock.
- **Курсы** — `/exchange/rates` всегда идёт в exchanger и обновляет кэш; `/exchange` берёт курс из in-memory кэша (TTL `RATES_CACHE_TTL`) и ходит в exchanger, только если в кэше пусто или устарело.
- **События** — после каждой операции (и успешной, и неуспешной) в топик `wallet.events` уходит событие: `event_id`, `type` (`deposit`/`withdraw`/`exchange`), `status` (`success`/`failed`), `user_id`, `amount`, `currency`, `to_currency`, `to_amount`, `error`, `created_at`. Ключ сообщения — `user_id`, поэтому события одного пользователя идут по порядку. Отправка асинхронная и не задерживает HTTP-ответ.

Известное ограничение: если Kafka недоступна, событие теряется (операция при этом выполнена, ошибка — в логе). Лечится outbox-паттерном.

## Конфигурация

| Переменная | По умолчанию | Описание |
|------------|--------------|----------|
| `LOG_LEVEL` | `info` | `debug` / `info` / `warn` / `error` |
| `HTTP_PORT` | `8080` | порт HTTP |
| `DB_HOST`, `DB_PORT` | `localhost`, `5432` | Postgres |
| `DB_USER`, `DB_PASSWORD` | `postgres`, `postgres` | |
| `DB_NAME`, `DB_SSLMODE` | `wallet`, `disable` | |
| `JWT_SECRET` | — (**обязательна**) | секрет подписи токенов |
| `JWT_TTL` | `24h` | срок жизни токена |
| `EXCHANGER_ADDR` | `localhost:50051` | адрес gw-exchanger |
| `RATES_CACHE_TTL` | `30s` | время жизни кэша курсов |
| `KAFKA_BROKERS` | `localhost:9094` | брокеры через запятую |
| `KAFKA_TOPIC` | `wallet.events` | топик событий |

## Запуск

### В Docker (из папки `task/`)

```bash
docker compose up -d --build
```

Миграции применяет `wallet-migrate`. В compose `JWT_SECRET` берётся из переменной окружения, по умолчанию — `dev_only_change_me` (только для разработки).

### Локально

Нужны Postgres, exchanger и Kafka: `docker compose up -d postgres gw-exchanger kafka-init` из `task/`.

```bash
make migrate-up
make run          # с config.env
```

Остальные команды: `make test` (юнит-тесты с `-race`), `make cover` (покрытие), `make swag` (перегенерировать Swagger), `make build`, `make docker-build`.

## Пример

```bash
curl -s localhost:8080/api/v1/register -d '{"username":"bob","password":"secret123","email":"bob@example.com"}'
TOKEN=$(curl -s localhost:8080/api/v1/login -d '{"username":"bob","password":"secret123"}' | jq -r .token)
curl -s localhost:8080/api/v1/wallet/deposit -H "Authorization: Bearer $TOKEN" -d '{"amount":100,"currency":"USD"}'
curl -s localhost:8080/api/v1/exchange -H "Authorization: Bearer $TOKEN" -d '{"from_currency":"USD","to_currency":"EUR","amount":50}'
curl -s localhost:8080/api/v1/balance -H "Authorization: Bearer $TOKEN"
```

## Структура

```
cmd/                     точка входа, graceful shutdown
docs/                    Swagger (генерируется swag)
internal/config          конфигурация
internal/handler         Gin: роуты, хендлеры, JWT-middleware, DTO
internal/service         бизнес-логика: auth, кошелёк, обмен, кэш курсов
internal/storages        интерфейс хранилища, модели, ошибки
  └── postgres/          реализация на pgx (транзакции, FOR UPDATE)
internal/exchanger       gRPC-клиент к gw-exchanger
internal/events          событие и публикация в Kafka
migrations/              SQL-миграции
pkg/logger               slog-логгер (JSON)
```