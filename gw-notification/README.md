# gw-notification

Читает события кошелька из Kafka (`wallet.events`) и сохраняет в MongoDB крупные операции — с суммой от `LARGE_AMOUNT` (по умолчанию 30 000) включительно. Сохраняются и успешные, и неуспешные операции (у неуспешных заполнено поле `error`).

## Как работает

1. Набирает пачку: до `BATCH_SIZE` сообщений или пока не пройдёт `BATCH_TIMEOUT` после первого.
2. Отбрасывает мелкие суммы и битые сообщения (битые — с ERROR в логе).
3. Сохраняет пачку одним `InsertMany`. При ошибке повторяет с растущей паузой (0.5 → 1 → 2 → 4 с…), не больше `RETRY_MAX_ATTEMPTS` раз; если не вышло — завершается с кодом 1 (в Docker перезапускается).
4. Только после успешной записи коммитит offset'ы в Kafka.

**Доставка at-least-once + идемпотентность:** если сервис упал до коммита, Kafka отдаст сообщения повторно. `_id` документа = `event_id`, поэтому повтор даёт duplicate key — такие записи пропускаются (WARN `duplicate transfer, skipped`), дублей в базе нет.

## Документ в MongoDB

База `notification`, коллекция `large_transfers`, индекс `{user_id: 1, created_at: -1}`.

| Поле | Тип | Описание |
|------|-----|----------|
| `_id` | string | `event_id` из wallet |
| `type` | string | `deposit` / `withdraw` / `exchange` |
| `status` | string | `success` / `failed` |
| `user_id` | int64 | пользователь |
| `amount`, `currency` | Decimal128, string | сумма операции |
| `to_amount`, `to_currency` | Decimal128, string | только для `exchange` |
| `error` | string | причина отказа, только для `failed` |
| `created_at` | date | когда событие создал wallet |
| `received_at` | date | когда его получил notification |

## Конфигурация

| Переменная | По умолчанию | Описание |
|------------|--------------|----------|
| `LOG_LEVEL` | `info` | `debug` / `info` / `warn` / `error` |
| `KAFKA_BROKERS` | `localhost:9094` | брокеры через запятую |
| `KAFKA_TOPIC` | `wallet.events` | топик |
| `KAFKA_GROUP_ID` | `gw-notification` | consumer group |
| `MONGO_URI` | `mongodb://localhost:27017` | адрес MongoDB |
| `MONGO_DATABASE` | `notification` | база |
| `MONGO_COLLECTION` | `large_transfers` | коллекция |
| `LARGE_AMOUNT` | `30000` | порог крупной суммы (включительно) |
| `BATCH_SIZE` | `100` | максимум сообщений в пачке |
| `BATCH_TIMEOUT` | `1s` | сколько ждать добора пачки |
| `RETRY_MAX_ATTEMPTS` | `5` | попыток записи пачки |

## Запуск

### В Docker (из папки `task/`)

```bash
docker compose up -d --build
docker compose logs -f gw-notification
```

### Локально

Нужны Kafka и MongoDB: `docker compose up -d kafka kafka-init mongo` из `task/`.

```bash
make run    # с config.env (Kafka на localhost:9094)
make test
```

### Посмотреть сохранённое

```bash
docker compose exec mongo mongosh notification --eval 'db.large_transfers.find().sort({created_at:-1}).limit(5)'
```