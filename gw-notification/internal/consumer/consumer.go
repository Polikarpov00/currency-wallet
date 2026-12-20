package consumer

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"time"

	"github.com/Polikarpov00/gw-notification/internal/storages"
	"github.com/segmentio/kafka-go"
	"github.com/shopspring/decimal"
)

const (
	saveTimeout    = 5 * time.Second        // одна попытка записи в Mongo
	firstRetryWait = 500 * time.Millisecond // пауза перед второй попыткой
)

type TransferSaver interface {
	SaveTransfers(ctx context.Context, ts []storages.Transfer) (duplicates []string, err error)
}

type Settings struct {
	LargeAmount  decimal.Decimal // порог «крупного» перевода, включительно
	BatchSize    int             // максимум сообщений в пачке
	BatchTimeout time.Duration   // сколько ждём добора пачки после первого сообщения
	MaxAttempts  int             // попыток записи пачки в Mongo
}

type Consumer struct {
	reader *kafka.Reader
	store  TransferSaver
	s      Settings
	log    *slog.Logger
}

func New(brokers []string, topic, groupID string, store TransferSaver, s Settings, log *slog.Logger) *Consumer {
	r := kafka.NewReader(kafka.ReaderConfig{
		Brokers:     brokers,
		Topic:       topic,
		GroupID:     groupID,
		StartOffset: kafka.FirstOffset,
		MinBytes:    1,
		MaxBytes:    10e6,
		MaxWait:     500 * time.Millisecond,
	})
	return &Consumer{reader: r, store: store, s: s, log: log}
}

func (c *Consumer) Run(ctx context.Context) error {
	c.log.Info("consumer started",
		slog.Int("batch_size", c.s.BatchSize),
		slog.String("batch_timeout", c.s.BatchTimeout.String()))
	for {
		batch, err := c.fetchBatch(ctx)
		if err != nil {
			if ctx.Err() != nil {
				return nil
			}
			return fmt.Errorf("fetch messages: %w", err)
		}

		if err := c.processBatch(ctx, batch); err != nil {
			if ctx.Err() != nil {
				return nil
			}
			first, last := batch[0], batch[len(batch)-1]
			return fmt.Errorf("process batch (first partition=%d offset=%d, last partition=%d offset=%d): %w",
				first.Partition, first.Offset, last.Partition, last.Offset, err)
		}

		if err := c.reader.CommitMessages(context.WithoutCancel(ctx), batch...); err != nil {
			return fmt.Errorf("commit offsets: %w", err)
		}
		c.log.Debug("batch committed", slog.Int("size", len(batch)))
	}
}

func (c *Consumer) fetchBatch(ctx context.Context) ([]kafka.Message, error) {
	first, err := c.reader.FetchMessage(ctx)
	if err != nil {
		return nil, err
	}
	batch := make([]kafka.Message, 0, c.s.BatchSize)
	batch = append(batch, first)

	batchCtx, cancel := context.WithTimeout(ctx, c.s.BatchTimeout)
	defer cancel()
	for len(batch) < c.s.BatchSize {
		msg, err := c.reader.FetchMessage(batchCtx)
		if err != nil {
			if ctx.Err() == nil && batchCtx.Err() != nil {
				break
			}
			return nil, err
		}
		batch = append(batch, msg)
	}
	return batch, nil
}

func (c *Consumer) processBatch(ctx context.Context, batch []kafka.Message) error {
	transfers := make([]storages.Transfer, 0, len(batch))
	for _, msg := range batch {
		if t, ok := c.parse(msg); ok {
			transfers = append(transfers, t)
		}
	}
	if len(transfers) == 0 {
		return nil
	}

	var duplicates []string
	err := retry(ctx, c.s.MaxAttempts, firstRetryWait, c.log, func() error {
		saveCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), saveTimeout)
		defer cancel()
		var err error
		duplicates, err = c.store.SaveTransfers(saveCtx, transfers)
		return err
	})
	if err != nil {
		return fmt.Errorf("save %d transfers: %w", len(transfers), err)
	}

	c.logSaved(transfers, duplicates)
	return nil
}

func (c *Consumer) parse(msg kafka.Message) (storages.Transfer, bool) {
	log := c.log.With(slog.Int("partition", msg.Partition), slog.Int64("offset", msg.Offset))

	var e walletEvent
	if err := json.Unmarshal(msg.Value, &e); err != nil || e.EventID == "" {
		log.Error("skip invalid message", slog.Any("error", err), slog.String("value", string(msg.Value)))
		return storages.Transfer{}, false
	}

	if e.Amount.LessThan(c.s.LargeAmount) {
		log.Debug("skip small transfer",
			slog.String("transaction_id", e.EventID),
			slog.String("amount", e.Amount.String()))
		return storages.Transfer{}, false
	}

	return storages.Transfer{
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
	}, true
}

func (c *Consumer) logSaved(transfers []storages.Transfer, duplicates []string) {
	dup := make(map[string]bool, len(duplicates))
	for _, id := range duplicates {
		dup[id] = true
	}
	for _, t := range transfers {
		log := c.log.With(
			slog.String("transaction_id", t.EventID),
			slog.String("type", t.Type),
			slog.Int64("user_id", t.UserID))
		if dup[t.EventID] {
			log.Warn("duplicate transfer, skipped")
			continue
		}
		log.Info("large transfer saved",
			slog.String("amount", t.Amount.String()),
			slog.String("currency", t.Currency))
	}
}

func (c *Consumer) Close() error {
	return c.reader.Close()
}
