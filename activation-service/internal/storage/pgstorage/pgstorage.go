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
		return nil, fmt.Errorf("создание таблицы активаций: %w", err)
	}
	return storage, nil
}

func (s *PGStorage) Close() {
	s.db.Close()
}

func (s *PGStorage) initTables(ctx context.Context) error {
	_, err := s.db.Exec(ctx, `
  CREATE TABLE IF NOT EXISTS activations (
   id BIGSERIAL PRIMARY KEY,
   promo_id BIGINT NOT NULL,
   user_id BIGINT NOT NULL,
   order_id BIGINT UNIQUE NOT NULL,
   discount_percent INT NOT NULL CHECK (discount_percent BETWEEN 1 AND 100),
   activated_at TIMESTAMPTZ NOT NULL
  );
  CREATE INDEX IF NOT EXISTS activations_user_time ON activations (user_id, activated_at DESC, id DESC);
  CREATE INDEX IF NOT EXISTS activations_promo_user ON activations (promo_id, user_id)`)
	return err
}
