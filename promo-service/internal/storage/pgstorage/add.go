package pgstorage

import (
	"context"
	"errors"

	"github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
	"promo-codes/promo-service/internal/models"
)

var ErrAlreadyExists = errors.New("промокод уже существует")

func (s *PGStorage) CreatePromo(ctx context.Context, promo models.PromoCode) (int64, error) {
	query, args, err := squirrel.Insert("promo_codes").
		Columns("code", "discount_percent", "valid_until", "usage_limit").
		Values(promo.Code, promo.DiscountPercent, promo.ValidUntil, promo.UsageLimit).
		Suffix("ON CONFLICT (code) DO NOTHING RETURNING id").
		PlaceholderFormat(squirrel.Dollar).ToSql()
	if err != nil {
		return 0, err
	}

	var id int64
	err = s.db.QueryRow(ctx, query, args...).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, ErrAlreadyExists
	}
	return id, err
}
