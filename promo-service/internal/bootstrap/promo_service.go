package bootstrap

import (
	"promo-codes/promo-service/internal/services/promoService"
	"promo-codes/promo-service/internal/storage/pgstorage"
)

func InitPromoService(storage *pgstorage.PGStorage, cache promoService.PromoCache) *promoService.PromoService {
	return promoService.NewPromoService(storage, cache)
}
