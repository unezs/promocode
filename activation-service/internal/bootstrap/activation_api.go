package bootstrap

import (
	api "promo-codes/activation-service/internal/api/activation_service_api"
	"promo-codes/activation-service/internal/services/activationService"
)

func InitActivationServiceAPI(service *activationService.ActivationService) *api.ActivationServiceAPI {
	return api.NewActivationServiceAPI(service)
}
