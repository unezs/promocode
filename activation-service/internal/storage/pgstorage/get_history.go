package pgstorage

import (
	"context"

	"promo-codes/activation-service/internal/models"

	"github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
)

func (s *PGStorage) GetHistory(ctx context.Context, userID int64) ([]models.Activation, error) {
	query, args, err := squirrel.Select("id", "promo_id", "user_id", "order_id", "discount_percent", "activated_at").
		From("activations").
		Where(squirrel.Eq{"user_id": userID}).
		OrderBy("activated_at DESC", "id DESC").
		PlaceholderFormat(squirrel.Dollar).ToSql()
	if err != nil {
		return nil, err
	}
	rows, err := s.db.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[models.Activation])
}
