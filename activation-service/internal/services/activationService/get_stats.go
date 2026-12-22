package activationService

import (
	"context"
	"errors"

	"promo-codes/activation-service/internal/models"
)

var ErrInvalidPromo = errors.New("идентификатор промокода должен быть положительным")

func (s *ActivationService) GetStats(ctx context.Context, promoID int64) (models.PromoStats, error) {
	if promoID <= 0 {
		return models.PromoStats{}, ErrInvalidPromo
	}
	return s.storage.GetStats(ctx, promoID)
}
