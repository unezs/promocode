package pgstorage

import (
	"context"

	"promo-codes/promo-service/internal/models"

	"github.com/jackc/pgx/v5"
)

func (s *PGStorage) PendingEvents(ctx context.Context) ([]models.PromoActivated, error) {
	rows, err := s.db.Query(ctx, `
  SELECT order_id, user_id, promo_id, discount_percent, activated_at
  FROM promo_applications
  WHERE published_at IS NULL
  ORDER BY activated_at, order_id
  LIMIT 100`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[models.PromoActivated])
}

func (s *PGStorage) MarkPublished(ctx context.Context, orderID int64) error {
	_, err := s.db.Exec(ctx, `
  UPDATE promo_applications SET published_at = now() WHERE order_id = $1`, orderID)
	return err
}
