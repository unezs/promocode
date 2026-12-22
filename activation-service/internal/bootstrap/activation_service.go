package bootstrap

import "promo-codes/activation-service/internal/services/activationService"

func InitActivationService(client activationService.PromoClient, storage activationService.ActivationStorage) *activationService.ActivationService {
	return activationService.NewActivationService(client, storage)
}
