package promo_activated_processor

import (
	"context"

	"promo-codes/activation-service/internal/models"
)

type ActivationStorage interface {
	AddActivation(ctx context.Context, activation models.Activation) error
}

type Processor struct {
	storage ActivationStorage
}

func NewProcessor(storage ActivationStorage) *Processor {
	return &Processor{storage: storage}
}
