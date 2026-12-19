package mongo

import (
	"context"
	"fmt"
	"time"

	"github.com/Polikarpov00/gw-notification/internal/storages"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type transferDoc struct {
	ID         string          `bson:"_id"` // event_id → повторная вставка даст duplicate key
	Type       string          `bson:"type"`
	Status     string          `bson:"status"`
	UserID     int64           `bson:"user_id"`
	Amount     bson.Decimal128 `bson:"amount"`
	Currency   string          `bson:"currency"`
	ToCurrency string          `bson:"to_currency,omitempty"`
	ToAmount   bson.Decimal128 `bson:"to_amount,omitempty"`
	Error      string          `bson:"error,omitempty"`
	CreatedAt  time.Time       `bson:"created_at"`
	ReceivedAt time.Time       `bson:"received_at"`
}

func (s *Storage) SaveTransfer(ctx context.Context, t storages.Transfer) error {
	amount, err := bson.ParseDecimal128(t.Amount.String())
	if err != nil {
		return fmt.Errorf("convert amount %s: %w", t.Amount, err)
	}
	doc := transferDoc{
		ID:         t.EventID,
		Type:       t.Type,
		Status:     t.Status,
		UserID:     t.UserID,
		Amount:     amount,
		Currency:   t.Currency,
		ToCurrency: t.ToCurrency,
		Error:      t.Error,
		CreatedAt:  t.CreatedAt,
		ReceivedAt: t.ReceivedAt,
	}
	if !t.ToAmount.IsZero() {
		if doc.ToAmount, err = bson.ParseDecimal128(t.ToAmount.String()); err != nil {
			return fmt.Errorf("convert to_amount %s: %w", t.ToAmount, err)
		}
	}

	if _, err := s.transfers.InsertOne(ctx, doc); err != nil {
		if mongo.IsDuplicateKeyError(err) {
			return storages.ErrAlreadyExists
		}
		return fmt.Errorf("insert transfer: %w", err)
	}
	return nil
}
