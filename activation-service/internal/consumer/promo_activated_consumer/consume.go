package promo_activated_consumer

import (
	"context"
	"errors"
	"log/slog"
	"time"

	processor "promo-codes/activation-service/internal/services/processors/promo_activated_processor"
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

		// При недоступной базе повторяем ту же запись, не переходя к следующей.
		for ctx.Err() == nil {
			err = c.processor.Handle(ctx, msg.Value)
			if err == nil {
				break
			}
			if errors.Is(err, processor.ErrInvalidEvent) {
				slog.Warn("пропущено некорректное событие", "partition", msg.Partition, "offset", msg.Offset)
				break
			}
			slog.Error("сохранение активации", "error", err)
			waitRetry(ctx)
		}
		if ctx.Err() != nil {
			return
		}
		if err := c.reader.CommitMessages(ctx, msg); err != nil {
			slog.Error("подтверждение сообщения Kafka", "error", err)
		}
	}
}

func waitRetry(ctx context.Context) {
	select {
	case <-ctx.Done():
	case <-time.After(time.Second):
	}
}
