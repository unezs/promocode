package activation_service_api

import (
	"context"

	"promo-codes/activation-service/internal/models"
	pb "promo-codes/activation-service/internal/pb/activation_api"
)

type activationService interface {
	ActivatePromo(ctx context.Context, req models.ActivateRequest) (models.ActivateResult, error)
}

type ActivationServiceAPI struct {
	pb.UnimplementedActivationServiceServer
	service activationService
}

func NewActivationServiceAPI(service activationService) *ActivationServiceAPI {
	return &ActivationServiceAPI{service: service}
}
