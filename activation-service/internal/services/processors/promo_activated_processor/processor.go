package promo_activated_processor

import (
	"context"

	"promo-codes/activation-service/internal/models"
)

type activationService interface {
	AddActivation(ctx context.Context, activation models.Activation) error
}

type Processor struct {
	service activationService
}

func NewProcessor(service activationService) *Processor {
	return &Processor{service: service}
}
