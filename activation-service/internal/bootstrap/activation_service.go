package bootstrap

import "promo-codes/activation-service/internal/services/activationService"

func InitActivationService(client activationService.PromoClient) *activationService.ActivationService {
	return activationService.NewActivationService(client)
}
