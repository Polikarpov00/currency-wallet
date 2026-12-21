# gw-analytics

Читает **все** события кошелька из Kafka (`wallet.events`), сохраняет их в ClickHouse и отдаёт метрики по HTTP: количество событий по типам/статусам, задержку доставки, долю ошибок и повторных доставок — с агрегацией по 1 мин, 5 мин, 1 час, 1 день, 1 неделя.

## Как работает

1. Набирает пачку: до `BATCH_SIZE` сообщений или пока не пройдёт `BATCH_TIMEOUT` после первого. Время получения (`consumed_at`) ставится каждому сообщению сразу при чтении.
2. Битые сообщения пропускает (ERROR в логе).
3. Пишет пачку в таблицу `deliveries` одним batch-insert. При ошибке повторяет с растущей паузой (0.5 → 1 → 2 → 4 с…), не больше `RETRY_MAX_ATTEMPTS` раз; если не вышло — завершается с кодом 1 (в Docker перезапускается).
4. Только после успешной записи коммитит offset'ы в Kafka.
5. Параллельно работает HTTP-сервер со статистикой.

**Доставка at-least-once + идемпотентность.** Повторно доставленное сообщение — это ещё одна строка в `deliveries` (так мы видим повторы). Materialized view копирует каждую вставку в `events` (`ReplacingMergeTree`, ключ `(created_at, event_id)`): дубли схлопываются, а чтение с `FINAL` всегда даёт каждое событие ровно один раз.

## Таблицы ClickHouse

База `analytics`, миграции в `migrations/` (применяет `analytics-migrate` в compose).

| Таблица | Движок | Что хранит |
|---------|--------|------------|
| `deliveries` | `MergeTree` | каждую доставку: поля события + `consumed_at`, `kafka_partition`, `kafka_offset` |
| `events` | `ReplacingMergeTree` | каждое событие один раз (читать с `FINAL`) |
| `events_mv` | materialized view | `deliveries` → `events` |

## API

Все эндпоинты — `GET`, ответ JSON.

| Эндпоинт | Что считает | Источник |
|----------|-------------|----------|
| `/api/v1/stats/events` | число событий по `type` и `status` | `events FINAL` |
| `/api/v1/stats/latency` | задержка «создано в wallet → первая доставка», мс: avg, p50, p95, p99, max | `deliveries`, `min(consumed_at)` по событию |
| `/api/v1/stats/errors` | `error_rate` = failed / events; `retry_rate` = (deliveries − events) / deliveries | `deliveries` |
| `/health` | `{"status":"ok"}` | — |

Параметры запроса:

| Параметр | По умолчанию | Описание |
|----------|--------------|----------|
| `period` | `1m` | шаг агрегации: `1m`, `5m`, `1h`, `1d`, `1w` (неделя — с понедельника) |
| `to` | сейчас | конец интервала, RFC3339, не включительно |
| `from` | `to` − 60 периодов | начало интервала, RFC3339, включительно |

Не больше 1000 корзин за запрос. Корзина события определяется по `created_at` (когда его создал wallet), время — UTC.

Ошибки: `400` — неверные параметры (текст в `error`), `500` — ошибка ClickHouse (подробности в логе сервиса).

Пример:

```bash
curl -s 'localhost:8082/api/v1/stats/errors?period=1h&from=2026-12-21T00:00:00Z&to=2026-12-22T00:00:00Z'
```

```json
{
  "period": "1h",
  "from": "2026-12-21T00:00:00Z",
  "to": "2026-12-22T00:00:00Z",
  "items": [
    {"bucket": "2026-12-21T14:00:00Z", "events": 4, "failed": 1, "error_rate": 0.25,
     "deliveries": 8, "redeliveries": 4, "retry_rate": 0.5}
  ]
}
```

## Конфигурация

| Переменная | По умолчанию | Описание |
|------------|--------------|----------|
| `LOG_LEVEL` | `info` | `debug` / `info` / `warn` / `error` |
| `HTTP_PORT` | `8082` | порт HTTP API |
| `KAFKA_BROKERS` | `localhost:9094` | брокеры через запятую |
| `KAFKA_TOPIC` | `wallet.events` | топик |
| `KAFKA_GROUP_ID` | `gw-analytics` | consumer group (своя, независимо от notification) |
| `CLICKHOUSE_ADDR` | `localhost:9000` | адрес ClickHouse (native-протокол) |
| `CLICKHOUSE_DATABASE` | `analytics` | база |
| `CLICKHOUSE_USER` | `analytics` | пользователь |
| `CLICKHOUSE_PASSWORD` | `analytics` | пароль |
| `BATCH_SIZE` | `1000` | максимум сообщений в пачке |
| `BATCH_TIMEOUT` | `1s` | сколько ждать добора пачки |
| `RETRY_MAX_ATTEMPTS` | `5` | попыток записи пачки |

## Запуск

### В Docker (из папки `task/`)

```bash
docker compose up -d --build
docker compose logs -f gw-analytics
curl -s localhost:8082/api/v1/stats/events
```

### Локально

Нужны Kafka и ClickHouse: `docker compose up -d kafka kafka-init clickhouse analytics-migrate` из `task/`.

```bash
make run    # с config.env (Kafka на localhost:9094, ClickHouse на localhost:9000)
make test
```

### Посмотреть данные напрямую

```bash
docker compose exec clickhouse clickhouse-client --user analytics --password analytics -d analytics \
  -q 'SELECT type, status, count() FROM events FINAL GROUP BY type, status'