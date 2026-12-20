package consumer

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"time"

	"github.com/Polikarpov00/gw-analytics/internal/storages"
	"github.com/segmentio/kafka-go"
)

const (
	saveTimeout    = 10 * time.Second
	firstRetryWait = 500 * time.Millisecond
)

type EventSaver interface {
	SaveEvents(ctx context.Context, events []storages.Event) error
}

type Settings struct {
	BatchSize    int
	BatchTimeout time.Duration
	MaxAttempts  int
}

type Consumer struct {
	reader *kafka.Reader
	store  EventSaver
	s      Settings
	log    *slog.Logger
}

func New(brokers []string, topic, groupID string, store EventSaver, s Settings, log *slog.Logger) *Consumer {
	r := kafka.NewReader(kafka.ReaderConfig{
		Brokers:     brokers,
		Topic:       topic,
		GroupID:     groupID, // своя группа → свои offset'ы, независимо от notification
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
		msgs, events, err := c.fetchBatch(ctx)
		if err != nil {
			if ctx.Err() != nil {
				return nil
			}
			return fmt.Errorf("fetch messages: %w", err)
		}

		if err := c.save(ctx, events); err != nil {
			if ctx.Err() != nil {
				return nil
			}
			first, last := msgs[0], msgs[len(msgs)-1]
			return fmt.Errorf("process batch (first partition=%d offset=%d, last partition=%d offset=%d): %w",
				first.Partition, first.Offset, last.Partition, last.Offset, err)
		}

		if err := c.reader.CommitMessages(context.WithoutCancel(ctx), msgs...); err != nil {
			return fmt.Errorf("commit offsets: %w", err)
		}
		c.log.Info("batch saved",
			slog.Int("messages", len(msgs)),
			slog.Int("events", len(events)),
			slog.Int("skipped", len(msgs)-len(events)))
	}
}

func (c *Consumer) fetchBatch(ctx context.Context) (msgs []kafka.Message, events []storages.Event, err error) {
	first, err := c.reader.FetchMessage(ctx)
	if err != nil {
		return nil, nil, err
	}
	msgs = make([]kafka.Message, 0, c.s.BatchSize)
	events = make([]storages.Event, 0, c.s.BatchSize)
	add := func(msg kafka.Message) {
		msgs = append(msgs, msg)
		if e, ok := c.parse(msg, time.Now().UTC()); ok {
			events = append(events, e)
		}
	}
	add(first)

	batchCtx, cancel := context.WithTimeout(ctx, c.s.BatchTimeout)
	defer cancel()
	for len(msgs) < c.s.BatchSize {
		msg, err := c.reader.FetchMessage(batchCtx)
		if err != nil {
			if ctx.Err() == nil && batchCtx.Err() != nil {
				break
			}
			return nil, nil, err
		}
		add(msg)
	}
	return msgs, events, nil
}

func (c *Consumer) save(ctx context.Context, events []storages.Event) error {
	if len(events) == 0 {
		return nil
	}
	err := retry(ctx, c.s.MaxAttempts, firstRetryWait, c.log, func() error {
		saveCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), saveTimeout)
		defer cancel()
		return c.store.SaveEvents(saveCtx, events)
	})
	if err != nil {
		return fmt.Errorf("save %d events: %w", len(events), err)
	}
	return nil
}

func (c *Consumer) parse(msg kafka.Message, consumedAt time.Time) (storages.Event, bool) {
	log := c.log.With(slog.Int("partition", msg.Partition), slog.Int64("offset", msg.Offset))

	var e walletEvent
	if err := json.Unmarshal(msg.Value, &e); err != nil {
		log.Error("skip invalid message", slog.Any("error", err), slog.String("value", string(msg.Value)))
		return storages.Event{}, false
	}
	if e.EventID == "" || e.Type == "" || e.CreatedAt.IsZero() {
		log.Error("skip incomplete event", slog.String("value", string(msg.Value)))
		return storages.Event{}, false
	}

	log.Debug("event received",
		slog.String("transaction_id", e.EventID),
		slog.String("type", e.Type),
		slog.String("status", e.Status))

	return storages.Event{
		EventID:    e.EventID,
		Type:       e.Type,
		Status:     e.Status,
		UserID:     e.UserID,
		Amount:     e.Amount,
		Currency:   e.Currency,
		ToCurrency: e.ToCurrency,
		ToAmount:   e.ToAmount,
		Error:      e.Error,
		CreatedAt:  e.CreatedAt.UTC(),
		ConsumedAt: consumedAt,
		Partition:  msg.Partition,
		Offset:     msg.Offset,
	}, true
}

func (c *Consumer) Close() error {
	return c.reader.Close()
}
