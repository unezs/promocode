package promoService

import (
	"context"
	"sync"

	"promo-codes/promo-service/internal/models"
)

type PromoStorage interface {
	ApplyPromo(context.Context, models.ApplyRequest) (models.ApplyResult, error)
	CreatePromo(ctx context.Context, promo models.PromoCode) (int64, error)
	GetPromoByCode(ctx context.Context, code string) (*models.PromoCode, error)
	DisablePromo(ctx context.Context, id int64) (string, error)
}

type PromoCache interface {
	Get(ctx context.Context, code string) (*models.PromoCode, error)
	Set(ctx context.Context, promo models.PromoCode) error
	Delete(ctx context.Context, code string) error
}

type PromoService struct {
	cacheMu sync.RWMutex
	cache   PromoCache
	storage PromoStorage
}

func NewPromoService(storage PromoStorage, cache PromoCache) *PromoService {
	return &PromoService{storage: storage, cache: cache}
}
