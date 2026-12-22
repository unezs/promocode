package promo_activated_processor

import (
	"context"
	"log/slog"
	"time"

	"promo-codes/promo-service/internal/models"
)

type Storage interface {
	PendingEvents(ctx context.Context) ([]models.PromoActivated, error)
	MarkPublished(ctx context.Context, orderID int64) error
}

type Producer interface {
	Publish(ctx context.Context, event models.PromoActivated) error
}

type Processor struct {
	storage  Storage
	producer Producer
}

func NewProcessor(storage Storage, producer Producer) *Processor {
	return &Processor{storage: storage, producer: producer}
}

func (p *Processor) Run(ctx context.Context) {
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if err := p.sendPending(ctx); err != nil && ctx.Err() == nil {
				slog.Error("публикация активаций", "error", err)
			}
		}
	}
}

func (p *Processor) sendPending(ctx context.Context) error {
	events, err := p.storage.PendingEvents(ctx)
	if err != nil {
		return err
	}
	for _, event := range events {
		if err := p.producer.Publish(ctx, event); err != nil {
			return err
		}
		// Только после подтверждения Kafka убираем запись из очереди.
		if err := p.storage.MarkPublished(ctx, event.OrderID); err != nil {
			return err
		}
	}
	return nil
}
