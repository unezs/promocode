package promo_activated_consumer

import (
	"context"
	"promo-codes/activation-service/internal/models"

	"github.com/segmentio/kafka-go"
)

type Processor interface {
	Handle(ctx context.Context, event models.PromoActivated) error
}

type messageReader interface {
	FetchMessage(context.Context) (kafka.Message, error)
	CommitMessages(context.Context, ...kafka.Message) error
	Close() error
}

type Consumer struct {
	reader    messageReader
	processor Processor
}

func NewConsumer(broker, topic, group string, processor Processor) *Consumer {
	reader := kafka.NewReader(kafka.ReaderConfig{
		Brokers:     []string{broker},
		Topic:       topic,
		GroupID:     group,
		StartOffset: kafka.FirstOffset,
	})
	return &Consumer{reader: reader, processor: processor}
}
