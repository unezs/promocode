package config

import (
	"errors"
	"fmt"
	"os"
	"time"

	"go.yaml.in/yaml/v4"
)

type Config struct {
	Database     DatabaseConfig     `yaml:"database"`
	Kafka        KafkaConfig        `yaml:"kafka"`
	PromoService PromoServiceConfig `yaml:"promo_service"`
}

type DatabaseConfig struct {
	Host     string `yaml:"host"`
	Port     int    `yaml:"port"`
	Username string `yaml:"username"`
	Password string `yaml:"password"`
	DBName   string `yaml:"name"`
	SSLMode  string `yaml:"ssl_mode"`
}

type KafkaConfig struct {
	Broker string `yaml:"broker"`
	Topic  string `yaml:"topic"`
	Group  string `yaml:"group"`
}

type PromoServiceConfig struct {
	GRPCAddr string        `yaml:"grpc_addr"`
	Timeout  time.Duration `yaml:"timeout"`
}

func LoadConfig(filename string) (*Config, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, err
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("чтение конфигурации: %w", err)
	}
	if broker := os.Getenv("KAFKA_BROKER"); broker != "" {
		cfg.Kafka.Broker = broker
	}
	if cfg.Kafka.Broker == "" || cfg.Kafka.Topic == "" || cfg.Kafka.Group == "" {
		return nil, errors.New("укажите адрес Kafka, топик и группу потребителей")
	}
	if addr := os.Getenv("PROMO_GRPC_ADDR"); addr != "" {
		cfg.PromoService.GRPCAddr = addr
	}
	if cfg.PromoService.GRPCAddr == "" {
		return nil, errors.New("не указан gRPC-адрес Promo Service")
	}
	if cfg.PromoService.Timeout <= 0 {
		return nil, errors.New("таймаут Promo Service должен быть положительным")
	}
	return &cfg, nil
}
