package config

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestLoadConfig(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	t.Setenv("KAFKA_BROKER", "")
	t.Setenv("PROMO_GRPC_ADDR", "")
	if _, err := LoadConfig(path); !os.IsNotExist(err) {
		t.Fatalf("отсутствующий файл: %v", err)
	}

	const kafka = "kafka: {broker: local:9092, topic: promo.activated, group: history}\n"
	for _, bad := range []string{"kafka: [", "kafka: {broker: local:9092}", kafka, kafka + "promo_service: {grpc_addr: localhost:50051, timeout: -1s}"} {
		if err := os.WriteFile(path, []byte(bad), 0600); err != nil {
			t.Fatal(err)
		}
		if _, err := LoadConfig(path); err == nil {
			t.Errorf("принята неверная конфигурация %q", bad)
		}
	}

	if err := os.WriteFile(path, []byte(kafka+"promo_service: {timeout: 3s}"), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("KAFKA_BROKER", "kafka:9094")
	t.Setenv("PROMO_GRPC_ADDR", "promo-service:50051")
	cfg, err := LoadConfig(path)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Kafka.Broker != "kafka:9094" || cfg.Kafka.Topic != "promo.activated" {
		t.Fatalf("Kafka: %+v", cfg.Kafka)
	}
	if cfg.PromoService.GRPCAddr != "promo-service:50051" || cfg.PromoService.Timeout != 3*time.Second {
		t.Fatalf("Promo Service: %+v", cfg.PromoService)
	}
}
