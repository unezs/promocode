package pgstorage

import (
	"context"
	"errors"

	"promo-codes/promo-service/internal/models"

	"github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
)

func (s *PGStorage) DisablePromo(ctx context.Context, id int64) (string, error) {
	query, args, err := squirrel.Update("promo_codes").
		Set("is_active", false).Where(squirrel.Eq{"id": id}).
		Suffix("RETURNING code").
		PlaceholderFormat(squirrel.Dollar).ToSql()
	if err != nil {
		return "", err
	}

	var code string
	err = s.db.QueryRow(ctx, query, args...).Scan(&code)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", models.ErrNotFound
	}
	return code, err
}
