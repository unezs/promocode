package promo_activated_consumer

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"time"

	"promo-codes/activation-service/internal/models"
)

func (c *Consumer) Consume(ctx context.Context) {
	defer c.reader.Close()
	for ctx.Err() == nil {
		msg, err := c.reader.FetchMessage(ctx)
		if err != nil {
			if ctx.Err() != nil {
				return
			}
			slog.Error("чтение из Kafka", "error", err)
			waitRetry(ctx)
			continue
		}

		err = c.process(ctx, msg.Value)
		if ctx.Err() != nil {
			return
		}
		if errors.Is(err, models.ErrInvalidEvent) {
			slog.Warn("пропущено некорректное событие", "partition", msg.Partition, "offset", msg.Offset)
		}
		if err := c.reader.CommitMessages(ctx, msg); err != nil {
			slog.Error("подтверждение сообщения Kafka", "error", err)
		}
	}
}

func (c *Consumer) process(ctx context.Context, data []byte) error {
	var event models.PromoActivated
	if err := json.Unmarshal(data, &event); err != nil {
		return models.ErrInvalidEvent
	}

	// Повторяем запись до восстановления базы, не сдвигая позицию в Kafka.
	for ctx.Err() == nil {
		err := c.processor.Handle(ctx, event)
		if err == nil || errors.Is(err, models.ErrInvalidEvent) {
			return err
		}
		slog.Error("сохранение активации", "error", err)
		waitRetry(ctx)
	}
	return ctx.Err()
}

func waitRetry(ctx context.Context) {
	select {
	case <-ctx.Done():
	case <-time.After(time.Second):
	}
}
