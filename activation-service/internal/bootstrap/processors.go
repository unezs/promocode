package bootstrap

import (
	"promo-codes/activation-service/internal/services/activationService"
	processor "promo-codes/activation-service/internal/services/processors/promo_activated_processor"
)

func InitPromoProcessor(service *activationService.ActivationService) *processor.Processor {
	return processor.NewProcessor(service)
}
