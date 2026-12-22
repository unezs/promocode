package pgstorage

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

type PGStorage struct {
	db *pgxpool.Pool
}

func NewPGStorage(ctx context.Context, connString string) (*PGStorage, error) {
	db, err := pgxpool.New(ctx, connString)
	if err != nil {
		return nil, fmt.Errorf("подключение к PostgreSQL: %w", err)
	}
	storage := &PGStorage{db: db}
	if err := storage.initTables(ctx); err != nil {
		db.Close()
		return nil, fmt.Errorf("создание таблицы промокодов: %w", err)
	}
	return storage, nil
}

func (s *PGStorage) Close() {
	s.db.Close()
}

func (s *PGStorage) initTables(ctx context.Context) error {
	_, err := s.db.Exec(ctx, `
  CREATE TABLE IF NOT EXISTS promo_codes (
   id BIGSERIAL PRIMARY KEY,
   code TEXT UNIQUE NOT NULL CHECK (btrim(code) <> ''),
   discount_percent INT NOT NULL CHECK (discount_percent BETWEEN 1 AND 100),
   valid_until TIMESTAMPTZ NOT NULL,
   usage_limit INT NOT NULL CHECK (usage_limit > 0),
   used_count INT NOT NULL DEFAULT 0 CHECK (used_count BETWEEN 0 AND usage_limit),
   is_active BOOLEAN NOT NULL DEFAULT TRUE
  );
  CREATE TABLE IF NOT EXISTS promo_applications (
   order_id BIGINT PRIMARY KEY,
   user_id BIGINT NOT NULL,
   promo_id BIGINT NOT NULL REFERENCES promo_codes(id),
   discount_percent INT NOT NULL,
   activated_at TIMESTAMPTZ NOT NULL DEFAULT clock_timestamp()
  );
  ALTER TABLE promo_applications ADD COLUMN IF NOT EXISTS published_at TIMESTAMPTZ;
  CREATE INDEX IF NOT EXISTS pending_applications ON promo_applications (activated_at, order_id)
  WHERE published_at IS NULL`)
	return err
}
