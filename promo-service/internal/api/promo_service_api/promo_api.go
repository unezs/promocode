package promo_service_api

import (
	"context"

	"promo-codes/promo-service/internal/models"
	pb "promo-codes/promo-service/internal/pb/promo_api"
)

type promoService interface {
	ApplyPromo(context.Context, models.ApplyRequest) (models.ApplyResult, error)
	CreatePromo(context.Context, models.PromoCode) (int64, error)
	CheckPromo(context.Context, string) (*models.PromoCode, error)
	DisablePromo(context.Context, int64) error
}

type PromoServiceAPI struct {
	pb.UnimplementedPromoServiceServer
	service promoService
}

func NewPromoServiceAPI(service promoService) *PromoServiceAPI {
	return &PromoServiceAPI{service: service}
}
