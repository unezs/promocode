package promo_activated_processor

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"promo-codes/activation-service/internal/models"
)

var ErrInvalidEvent = errors.New("некорректное событие активации")

type promoActivated struct {
	OrderID         int64     `json:"order_id"`
	UserID          int64     `json:"user_id"`
	PromoID         int64     `json:"promo_id"`
	DiscountPercent int       `json:"discount_percent"`
	ActivatedAt     time.Time `json:"activated_at"`
}

func (p *Processor) Handle(ctx context.Context, data []byte) error {
	var event promoActivated
	if err := json.Unmarshal(data, &event); err != nil {
		return ErrInvalidEvent
	}
	if event.OrderID <= 0 || event.UserID <= 0 || event.PromoID <= 0 || event.ActivatedAt.IsZero() ||
		event.DiscountPercent < 1 || event.DiscountPercent > 100 {
		return ErrInvalidEvent
	}

	return p.storage.AddActivation(ctx, models.Activation{
		OrderID:         event.OrderID,
		UserID:          event.UserID,
		PromoID:         event.PromoID,
		DiscountPercent: event.DiscountPercent,
		ActivatedAt:     event.ActivatedAt,
	})
}
