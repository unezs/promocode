package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadConfig(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	t.Setenv("KAFKA_BROKER", "")

	if _, err := LoadConfig(path); !os.IsNotExist(err) {
		t.Fatalf("отсутствующий файл: %v", err)
	}

	const kafka = "kafka: {broker: local:9092, topic: promo.activated}\n"
	for _, bad := range []string{"kafka: ["} {
		if err := os.WriteFile(path, []byte(bad), 0600); err != nil {
			t.Fatal(err)
		}
		if _, err := LoadConfig(path); err == nil {
			t.Errorf("принята неверная конфигурация %q", bad)
		}
	}

	if err := os.WriteFile(path, []byte(kafka), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("KAFKA_BROKER", "kafka:9094")

	cfg, err := LoadConfig(path)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Kafka.Broker != "kafka:9094" || cfg.Kafka.Topic != "promo.activated" {
		t.Fatalf("Kafka: %+v", cfg.Kafka)
	}

}
