package storages

import (
	"time"

	"github.com/shopspring/decimal"
)

type Transfer struct {
	EventID    string
	Type       string
	Status     string
	UserID     int64
	Amount     decimal.Decimal
	Currency   string
	ToCurrency string
	ToAmount   decimal.Decimal
	Error      string
	CreatedAt  time.Time // когда событие создал wallet
	ReceivedAt time.Time // когда его получил notification
}
