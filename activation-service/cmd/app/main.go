package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"sync"
	"syscall"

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

	service := bootstrap.InitActivationService(client, storage)
	processor := bootstrap.InitPromoProcessor(service)
	consumer := bootstrap.InitPromoConsumer(cfg, processor)
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	var workers sync.WaitGroup
	workers.Go(func() { consumer.Consume(ctx) })

	api := bootstrap.InitActivationServiceAPI(service)
	err = bootstrap.AppRun(ctx, api)
	stop()
	// Дожидаемся выхода из группы Kafka до закрытия базы.
	workers.Wait()
	return err
}
