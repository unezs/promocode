package pgstorage

import (
	"context"

	"promo-codes/activation-service/internal/models"

	"github.com/Masterminds/squirrel"
)

func (s *PGStorage) GetStats(ctx context.Context, promoID int64) (models.PromoStats, error) {
	query, args, err := squirrel.Select("COUNT(*)", "COUNT(DISTINCT user_id)").
		From("activations").
		Where(squirrel.Eq{"promo_id": promoID}).
		PlaceholderFormat(squirrel.Dollar).ToSql()
	if err != nil {
		return models.PromoStats{}, err
	}

	var stats models.PromoStats
	err = s.db.QueryRow(ctx, query, args...).Scan(&stats.ActivationCount, &stats.UniqueUsers)
	return stats, err
}
