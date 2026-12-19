package consumer

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/Polikarpov00/gw-notification/internal/storages"
	"github.com/segmentio/kafka-go"
	"github.com/shopspring/decimal"
)

const saveTimeout = 5 * time.Second

type TransferSaver interface {
	SaveTransfer(ctx context.Context, t storages.Transfer) error
}

type Consumer struct {
	reader      *kafka.Reader
	store       TransferSaver
	largeAmount decimal.Decimal
	log         *slog.Logger
}

func New(brokers []string, topic, groupID string, store TransferSaver, largeAmount decimal.Decimal, log *slog.Logger) *Consumer {
	r := kafka.NewReader(kafka.ReaderConfig{
		Brokers:     brokers,
		Topic:       topic,
		GroupID:     groupID,
		StartOffset: kafka.FirstOffset,
		MinBytes:    1,
		MaxBytes:    10e6,
		MaxWait:     500 * time.Millisecond,
	})
	return &Consumer{reader: r, store: store, largeAmount: largeAmount, log: log}
}

func (c *Consumer) Run(ctx context.Context) error {
	c.log.Info("consumer started")
	for {

		msg, err := c.reader.FetchMessage(ctx)
		if err != nil {
			if ctx.Err() != nil {
				return nil
			}
			return fmt.Errorf("fetch message: %w", err)
		}

		if err := c.handle(ctx, msg); err != nil {

			return fmt.Errorf("handle message partition=%d offset=%d: %w", msg.Partition, msg.Offset, err)
		}

		if err := c.reader.CommitMessages(context.WithoutCancel(ctx), msg); err != nil {
			return fmt.Errorf("commit offset: %w", err)
		}
	}
}

func (c *Consumer) handle(ctx context.Context, msg kafka.Message) error {
	log := c.log.With(slog.Int("partition", msg.Partition), slog.Int64("offset", msg.Offset))

	var e walletEvent
	if err := json.Unmarshal(msg.Value, &e); err != nil || e.EventID == "" {
		log.Error("skip invalid message", slog.Any("error", err), slog.String("value", string(msg.Value)))
		return nil
	}
	log = log.With(slog.String("transaction_id", e.EventID), slog.String("type", e.Type), slog.Int64("user_id", e.UserID))

	if e.Amount.LessThan(c.largeAmount) {
		log.Debug("skip small transfer", slog.String("amount", e.Amount.String()))
		return nil
	}

	saveCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), saveTimeout)
	defer cancel()

	err := c.store.SaveTransfer(saveCtx, storages.Transfer{
		EventID:    e.EventID,
		Type:       e.Type,
		Status:     e.Status,
		UserID:     e.UserID,
		Amount:     e.Amount,
		Currency:   e.Currency,
		ToCurrency: e.ToCurrency,
		ToAmount:   e.ToAmount,
		Error:      e.Error,
		CreatedAt:  e.CreatedAt,
		ReceivedAt: time.Now().UTC(),
	})
	switch {
	case errors.Is(err, storages.ErrAlreadyExists):
		log.Warn("duplicate transfer, skipped")
		return nil
	case err != nil:
		return fmt.Errorf("save transfer %s: %w", e.EventID, err)
	}

	log.Info("large transfer saved", slog.String("amount", e.Amount.String()), slog.String("currency", e.Currency))
	return nil
}

func (c *Consumer) Close() error {
	return c.reader.Close()
}
