package events

import (
	"context"
	"encoding/json"
	"log/slog"
	"strconv"
	"time"

	"github.com/segmentio/kafka-go"
)

type KafkaPublisher struct {
	w   *kafka.Writer
	log *slog.Logger
}

func NewKafkaPublisher(brokers []string, topic string, log *slog.Logger) *KafkaPublisher {
	w := &kafka.Writer{
		Addr:         kafka.TCP(brokers...),
		Topic:        topic,
		Balancer:     &kafka.Hash{},
		RequiredAcks: kafka.RequireAll,
		BatchTimeout: 10 * time.Millisecond,
		Async:        true,
		Completion: func(msgs []kafka.Message, err error) {
			if err != nil {
				log.Error("kafka publish failed", slog.Int("messages", len(msgs)), slog.Any("error", err))
			}
		},
	}
	return &KafkaPublisher{w: w, log: log}
}

func (p *KafkaPublisher) Publish(ctx context.Context, e Event) {
	value, err := json.Marshal(e)
	if err != nil {
		p.log.Error("marshal event", slog.String("transaction_id", e.EventID), slog.Any("error", err))
		return
	}
	msg := kafka.Message{
		Key:   []byte(strconv.FormatInt(e.UserID, 10)),
		Value: value,
	}
	if err := p.w.WriteMessages(ctx, msg); err != nil {
		p.log.Error("enqueue event", slog.String("transaction_id", e.EventID), slog.Any("error", err))
		return
	}
	p.log.Debug("event enqueued", slog.String("transaction_id", e.EventID),
		slog.String("type", e.Type), slog.String("status", e.Status))
}

func (p *KafkaPublisher) Close() error {
	return p.w.Close()
}
