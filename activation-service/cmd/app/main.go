package main

import (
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

	service := bootstrap.InitActivationService(client)
	api := bootstrap.InitActivationServiceAPI(service)
	return bootstrap.AppRun(api)
}
