package bootstrap

import (
	"promo-codes/activation-service/config"
	consumer "promo-codes/activation-service/internal/consumer/promo_activated_consumer"
)

func InitPromoConsumer(cfg *config.Config, processor consumer.Processor) *consumer.Consumer {
	return consumer.NewConsumer(cfg.Kafka.Broker, cfg.Kafka.Topic, cfg.Kafka.Group, processor)
}
