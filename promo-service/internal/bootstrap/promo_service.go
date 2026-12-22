package bootstrap

import (
	"promo-codes/promo-service/internal/services/promoService"
	"promo-codes/promo-service/internal/storage/pgstorage"
)

func InitPromoService(storage *pgstorage.PGStorage) *promoService.PromoService {
	return promoService.NewPromoService(storage)
}
