package bootstrap

import (
	"context"
	"errors"
	"testing"

	"promo-codes/activation-service/config"
)

func TestDatabaseStartupErrors(t *testing.T) {
	cfg := &config.Config{}
	cfg.Database.Host = "127.0.0.1"
	cfg.Database.Port = 5432
	cfg.Database.SSLMode = "disable"

	// Ошибочный DATABASE_URL должен иметь приоритет над настройками файла.
	t.Setenv("DATABASE_URL", "postgres://localhost:bad-port/db")
	if db, err := InitPGStorage(t.Context(), cfg); err == nil {
		db.Close()
		t.Fatal("принят неверный адрес базы")
	}

	t.Setenv("DATABASE_URL", "")
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if db, err := InitPGStorage(ctx, cfg); !errors.Is(err, context.Canceled) {
		if db != nil {
			db.Close()
		}
		t.Fatalf("ожидалась отмена запуска, получено %v", err)
	}
}
