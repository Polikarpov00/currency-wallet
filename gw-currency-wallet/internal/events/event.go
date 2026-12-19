package events

import (
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

const (
	TypeDeposit  = "deposit"
	TypeWithdraw = "withdraw"
	TypeExchange = "exchange"

	StatusSuccess = "success"
	StatusFailed  = "failed"
)

type Event struct {
	EventID    string          `json:"event_id"`
	Type       string          `json:"type"`
	Status     string          `json:"status"`
	UserID     int64           `json:"user_id"`
	Amount     decimal.Decimal `json:"amount"`
	Currency   string          `json:"currency"`
	ToCurrency string          `json:"to_currency,omitempty"`
	ToAmount   decimal.Decimal `json:"to_amount,omitzero"`
	Error      string          `json:"error,omitempty"`
	CreatedAt  time.Time       `json:"created_at"`
}

func New(typ string, userID int64, currency string, amount decimal.Decimal, opErr error) Event {
	e := Event{
		EventID:   uuid.NewString(),
		Type:      typ,
		Status:    StatusSuccess,
		UserID:    userID,
		Amount:    amount,
		Currency:  currency,
		CreatedAt: time.Now().UTC(),
	}
	if opErr != nil {
		e.Status = StatusFailed
		e.Error = opErr.Error()
	}
	return e
}
