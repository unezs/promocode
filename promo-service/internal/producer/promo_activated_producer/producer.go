package promo_activated_producer

import (
	"context"
	"encoding/json"
	"strconv"
	"time"

	"promo-codes/promo-service/internal/models"

	"github.com/segmentio/kafka-go"
)

type Producer struct {
	writer *kafka.Writer
}

func NewProducer(broker, topic string) *Producer {
	return &Producer{writer: &kafka.Writer{
		Addr:                   kafka.TCP(broker),
		Topic:                  topic,
		Balancer:               &kafka.Hash{},
		RequiredAcks:           kafka.RequireAll,
		AllowAutoTopicCreation: true,
		BatchSize:              1,
		MaxAttempts:            2,
		WriteTimeout:           5 * time.Second,
		ReadTimeout:            5 * time.Second,
	}}
}

func (p *Producer) Publish(ctx context.Context, event models.PromoActivated) error {
	data, err := json.Marshal(event)
	if err != nil {
		return err
	}
	return p.writer.WriteMessages(ctx, kafka.Message{
		Key:   []byte(strconv.FormatInt(event.OrderID, 10)),
		Value: data,
	})
}

func (p *Producer) Close() error {
	return p.writer.Close()
}
