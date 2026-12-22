package activationService

import (
	"context"

	"promo-codes/activation-service/internal/models"
)

func (s *ActivationService) AddActivation(ctx context.Context, a models.Activation) error {
	if a.UserID <= 0 || a.OrderID <= 0 || a.PromoID <= 0 || a.ActivatedAt.IsZero() ||
		a.DiscountPercent < 1 || a.DiscountPercent > 100 {
		return models.ErrInvalidEvent
	}
	return s.storage.AddActivation(ctx, a)
}
