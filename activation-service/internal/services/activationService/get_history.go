package activationService

import (
	"context"

	"promo-codes/activation-service/internal/models"
)

func (s *ActivationService) GetHistory(ctx context.Context, userID int64) ([]models.Activation, error) {
	if userID <= 0 {
		return nil, ErrInvalidUser
	}
	return s.storage.GetHistory(ctx, userID)
}
