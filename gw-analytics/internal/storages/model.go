package storages

import (
	"time"

	"github.com/shopspring/decimal"
)

type Event struct {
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
	ConsumedAt time.Time // когда его получил analytics
	Partition  int       // откуда пришло — для отладки повторов
	Offset     int64
}
