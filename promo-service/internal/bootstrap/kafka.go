package bootstrap

import (
	"promo-codes/promo-service/config"
	producer "promo-codes/promo-service/internal/producer/promo_activated_producer"
	processor "promo-codes/promo-service/internal/services/processors/promo_activated_processor"
)

func InitPromoProducer(cfg *config.Config) *producer.Producer {
	return producer.NewProducer(cfg.Kafka.Broker, cfg.Kafka.Topic)
}

func InitPromoProcessor(storage processor.Storage, publisher processor.Producer) *processor.Processor {
	return processor.NewProcessor(storage, publisher)
}
