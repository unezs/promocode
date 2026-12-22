package promoService

import (
	"context"

	"promo-codes/promo-service/internal/models"
)

type PromoStorage interface {
	CreatePromo(ctx context.Context, promo models.PromoCode) (int64, error)
	GetPromoByCode(ctx context.Context, code string) (*models.PromoCode, error)
	DisablePromo(ctx context.Context, id int64) error
}

type PromoService struct {
	storage PromoStorage
}

func NewPromoService(storage PromoStorage) *PromoService {
	return &PromoService{storage: storage}
}
