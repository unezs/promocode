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
	service := bootstrap.InitPromoService(storage, cache)
	api := bootstrap.InitPromoServiceAPI(service)
	return bootstrap.AppRun(api)
}
