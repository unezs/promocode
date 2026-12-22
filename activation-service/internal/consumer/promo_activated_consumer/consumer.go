package promo_activated_consumer

import (
	"context"

	"github.com/segmentio/kafka-go"
)

type Processor interface {
	Handle(ctx context.Context, data []byte) error
}

type Consumer struct {
	reader    *kafka.Reader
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
