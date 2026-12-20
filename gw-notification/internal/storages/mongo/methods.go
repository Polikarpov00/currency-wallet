package mongo

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/Polikarpov00/gw-notification/internal/storages"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

const codeDuplicateKey = 11000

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

func toDoc(t storages.Transfer) (transferDoc, error) {
	amount, err := bson.ParseDecimal128(t.Amount.String())
	if err != nil {
		return transferDoc{}, fmt.Errorf("convert amount %s: %w", t.Amount, err)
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
			return transferDoc{}, fmt.Errorf("convert to_amount %s: %w", t.ToAmount, err)
		}
	}
	return doc, nil
}

func (s *Storage) SaveTransfers(ctx context.Context, ts []storages.Transfer) ([]string, error) {
	if len(ts) == 0 {
		return nil, nil
	}
	docs := make([]any, 0, len(ts))
	for _, t := range ts {
		doc, err := toDoc(t)
		if err != nil {
			return nil, err
		}
		docs = append(docs, doc)
	}

	_, err := s.transfers.InsertMany(ctx, docs, options.InsertMany().SetOrdered(false))
	if err == nil {
		return nil, nil
	}

	var bwe mongo.BulkWriteException
	if !errors.As(err, &bwe) || bwe.WriteConcernError != nil || len(bwe.WriteErrors) == 0 {
		return nil, fmt.Errorf("insert transfers: %w", err)
	}
	duplicates := make([]string, 0, len(bwe.WriteErrors))
	for _, we := range bwe.WriteErrors {
		if we.Code != codeDuplicateKey {
			return nil, fmt.Errorf("insert transfers: %w", err)
		}
		duplicates = append(duplicates, ts[we.Index].EventID)
	}
	return duplicates, nil
}
