package bootstrap

import processor "promo-codes/activation-service/internal/services/processors/promo_activated_processor"

func InitPromoProcessor(storage processor.ActivationStorage) *processor.Processor {
	return processor.NewProcessor(storage)
}
