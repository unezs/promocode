package main

import (
	"context"
	"log"
	"os"

	"promo-codes/promo-service/config"
	"promo-codes/promo-service/internal/bootstrap"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	path := os.Getenv("configPath")
	if path == "" {
		path = "config.yaml"
	}
	cfg, err := config.LoadConfig(path)
	if err != nil {
		return err
	}

	storage, err := bootstrap.InitPGStorage(context.Background(), cfg)
	if err != nil {
		return err
	}
	defer storage.Close()

	cache := bootstrap.InitRedis(cfg)
	defer cache.Close()

	producer := bootstrap.InitPromoProducer(cfg)
	defer producer.Close()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	processor := bootstrap.InitPromoProcessor(storage, producer)
	go processor.Run(ctx)

	service := bootstrap.InitPromoService(storage, cache)
	api := bootstrap.InitPromoServiceAPI(service)
	return bootstrap.AppRun(api)
}
