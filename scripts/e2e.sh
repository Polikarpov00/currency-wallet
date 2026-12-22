#!/usr/bin/env bash
# Сквозная проверка: регистрация → логин → пополнение → обмен → крупный перевод
# → событие видно в MongoDB (notification) и в ClickHouse (analytics).
# Запуск из папки task/ при поднятом стеке: ./scripts/e2e.sh
# Нужны: curl, jq, docker compose.
set -euo pipefail

WALLET="${WALLET_URL:-http://localhost:8080}/api/v1"
ANALYTICS="${ANALYTICS_URL:-http://localhost:8082}/api/v1"
COMPOSE="${COMPOSE:-docker compose}"   # для другого стенда: COMPOSE="docker compose -p xxx -f file.yml"
WAIT_SECONDS=20
TMP=$(mktemp)
trap 'rm -f "$TMP"' EXIT

FAILED=0
pass() { echo "  ✅ $1"; }
fail() { echo "  ❌ $1"; FAILED=1; }

# expect <описание> <ожидаемый HTTP-код> <метод> <путь> [тело]
# Выполняет запрос к wallet, проверяет код ответа, тело кладёт в $BODY.
expect() {
  local desc=$1 want=$2 method=$3 path=$4 data=${5:-}
  local args=(-s -o "$TMP" -w '%{http_code}' -X "$method" "$WALLET$path" -H 'Content-Type: application/json')
  [[ -n "${TOKEN:-}" ]] && args+=(-H "Authorization: Bearer $TOKEN")
  [[ -n "$data" ]] && args+=(-d "$data")
  local code
  code=$(curl "${args[@]}")
  BODY=$(cat "$TMP")
  if [[ "$code" == "$want" ]]; then pass "$desc → $code"; else fail "$desc → $code (ждали $want): $BODY"; fi
}

# eventually <описание> <ожидаемое> <команда...>
# События идут через Kafka асинхронно — повторяем команду, пока не получим ожидаемое.
eventually() {
  local desc=$1 want=$2; shift 2
  local got=""
  for ((i = 0; i < WAIT_SECONDS; i++)); do
    got=$("$@" 2>/dev/null || true)
    [[ "$got" == "$want" ]] && { pass "$desc: $got"; return; }
    sleep 1
  done
  fail "$desc: получили '$got', ждали '$want'"
}

LOGIN="e2e_$(date +%s)"
echo "== wallet (пользователь $LOGIN)"
expect "регистрация"              201 POST /register "{\"username\":\"$LOGIN\",\"password\":\"secret123\",\"email\":\"$LOGIN@example.com\"}"
expect "повторная регистрация"    400 POST /register "{\"username\":\"$LOGIN\",\"password\":\"secret123\",\"email\":\"$LOGIN@example.com\"}"
expect "логин с неверным паролем" 401 POST /login    "{\"username\":\"$LOGIN\",\"password\":\"wrong-pass\"}"
expect "логин"                    200 POST /login    "{\"username\":\"$LOGIN\",\"password\":\"secret123\"}"
TOKEN=$(jq -r .token <<<"$BODY")
# user_id лежит в токене (claim sub) — по нему потом ищем события в Mongo и ClickHouse
USER_ID=$(jq -rR 'split(".")[1] | @base64d | fromjson | .sub' <<<"$TOKEN")
echo "  user_id = $USER_ID"

TOKEN_SAVED=$TOKEN; TOKEN=""
expect "баланс без токена"            401 GET  /balance
TOKEN=$TOKEN_SAVED

expect "крупное пополнение 50000 USD" 200 POST /wallet/deposit  '{"amount":50000,"currency":"USD"}'
expect "пополнение 100 EUR"           200 POST /wallet/deposit  '{"amount":100,"currency":"EUR"}'
expect "вывод больше баланса"         400 POST /wallet/withdraw '{"amount":500,"currency":"EUR"}'
expect "курсы валют"                  200 GET  /exchange/rates
expect "обмен 100 USD → EUR"          200 POST /exchange        '{"from_currency":"USD","to_currency":"EUR","amount":100}'
expect "крупный вывод 30000 USD"      200 POST /wallet/withdraw '{"amount":30000,"currency":"USD"}'
expect "баланс"                       200 GET  /balance
echo "  баланс: $(jq -c .balance <<<"$BODY")"
[[ $(jq .balance.USD <<<"$BODY") == 19900 ]] && pass "USD = 50000 − 100 − 30000 = 19900" || fail "USD: $(jq .balance.USD <<<"$BODY"), ждали 19900"

echo "== gw-notification (MongoDB): крупные операции ≥ 30000"
mongo_count() {
  $COMPOSE exec -T mongo mongosh notification --quiet --eval "db.large_transfers.countDocuments({user_id: $USER_ID})"
}
eventually "документов в large_transfers" 2 mongo_count

echo "== gw-analytics (ClickHouse): все операции"
ch() {
  $COMPOSE exec -T clickhouse clickhouse-client --user analytics --password analytics -d analytics -q "$1"
}
eventually "событий в events FINAL" 5 ch "SELECT count() FROM events FINAL WHERE user_id = $USER_ID"
eventually "разбивка type/status" \
  "deposit/success:2 exchange/success:1 withdraw/failed:1 withdraw/success:1" \
  ch "SELECT arrayStringConcat(groupArray(concat(type, '/', status, ':', toString(c))), ' ')
      FROM (SELECT type, status, count() AS c FROM events FINAL WHERE user_id = $USER_ID
            GROUP BY type, status ORDER BY type, status)"

code=$(curl -s -o "$TMP" -w '%{http_code}' "$ANALYTICS/stats/latency?period=1h")
[[ "$code" == 200 && $(jq '.items | length' "$TMP") -gt 0 ]] \
  && pass "stats/latency: p95 = $(jq '.items[-1].p95_ms | round' "$TMP") мс" \
  || fail "stats/latency → $code: $(cat "$TMP")"

echo
if [[ $FAILED == 0 ]]; then echo "ВСЁ ОК"; else echo "ЕСТЬ ОШИБКИ"; exit 1; fi