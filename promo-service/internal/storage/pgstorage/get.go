package pgstorage

import (
	"context"
	"errors"

	"github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
	"promo-codes/promo-service/internal/models"
)

var ErrNotFound = errors.New("промокод не найден")

func (s *PGStorage) GetPromoByCode(ctx context.Context, code string) (*models.PromoCode, error) {
	query, args, err := squirrel.Select("id", "code", "discount_percent", "valid_until", "usage_limit", "used_count", "is_active").
		From("promo_codes").Where(squirrel.Eq{"code": code}).
		PlaceholderFormat(squirrel.Dollar).ToSql()
	if err != nil {
		return nil, err
	}

	var promo models.PromoCode
	err = s.db.QueryRow(ctx, query, args...).Scan(&promo.ID, &promo.Code, &promo.DiscountPercent,
		&promo.ValidUntil, &promo.UsageLimit, &promo.UsedCount, &promo.IsActive)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &promo, nil
}
