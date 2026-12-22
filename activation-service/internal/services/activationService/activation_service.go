package activationService

import (
	"context"

	"promo-codes/activation-service/internal/models"
)

type PromoClient interface {
	ApplyPromo(ctx context.Context, req models.ActivateRequest) (models.ActivateResult, error)
}

type ActivationStorage interface {
	AddActivation(ctx context.Context, activation models.Activation) error
	GetHistory(ctx context.Context, userID int64) ([]models.Activation, error)
	GetStats(ctx context.Context, promoID int64) (models.PromoStats, error)
}

type ActivationService struct {
	storage     ActivationStorage
	promoClient PromoClient
}

func NewActivationService(client PromoClient, storage ActivationStorage) *ActivationService {
	return &ActivationService{promoClient: client, storage: storage}
}
