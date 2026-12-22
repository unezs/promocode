package activationService

import (
	"context"

	"promo-codes/activation-service/internal/models"
)

type PromoClient interface {
	ApplyPromo(ctx context.Context, req models.ActivateRequest) (models.ActivateResult, error)
}

type ActivationService struct {
	promoClient PromoClient
}

func NewActivationService(client PromoClient) *ActivationService {
	return &ActivationService{promoClient: client}
}
