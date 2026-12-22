package bootstrap

import (
	api "promo-codes/promo-service/internal/api/promo_service_api"
	"promo-codes/promo-service/internal/services/promoService"
)

func InitPromoServiceAPI(service *promoService.PromoService) *api.PromoServiceAPI {
	return api.NewPromoServiceAPI(service)
}
