package consumer

import (
	"time"

	"github.com/shopspring/decimal"
)

type walletEvent struct {
	EventID    string          `json:"event_id"`
	Type       string          `json:"type"`
	Status     string          `json:"status"`
	UserID     int64           `json:"user_id"`
	Amount     decimal.Decimal `json:"amount"`
	Currency   string          `json:"currency"`
	ToCurrency string          `json:"to_currency"`
	ToAmount   decimal.Decimal `json:"to_amount"`
	Error      string          `json:"error"`
	CreatedAt  time.Time       `json:"created_at"`
}
