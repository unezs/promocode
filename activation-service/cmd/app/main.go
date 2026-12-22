package main

import (
	"context"
	"log"
	"os"

	"promo-codes/activation-service/config"
	"promo-codes/activation-service/internal/bootstrap"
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

	client, err := bootstrap.InitPromoClient(cfg)
	if err != nil {
		return err
	}
	defer client.Close()

	storage, err := bootstrap.InitPGStorage(context.Background(), cfg)
	if err != nil {
		return err
	}
	defer storage.Close()

	processor := bootstrap.InitPromoProcessor(storage)
	consumer := bootstrap.InitPromoConsumer(cfg, processor)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go consumer.Consume(ctx)

	service := bootstrap.InitActivationService(client, storage)
	api := bootstrap.InitActivationServiceAPI(service)
	return bootstrap.AppRun(api)
}
