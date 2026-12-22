package promo_activated_processor

import (
	"context"

	"promo-codes/activation-service/internal/models"
)

func (p *Processor) Handle(ctx context.Context, event models.PromoActivated) error {
	return p.service.AddActivation(ctx, models.Activation{
		OrderID:         event.OrderID,
		UserID:          event.UserID,
		PromoID:         event.PromoID,
		DiscountPercent: event.DiscountPercent,
		ActivatedAt:     event.ActivatedAt,
	})
}
