package pgstorage

import (
	"context"
	"github.com/Masterminds/squirrel"
)

func (s *PGStorage) DisablePromo(ctx context.Context, id int64) error {
	query, args, err := squirrel.Update("promo_codes").
		Set("is_active", false).Where(squirrel.Eq{"id": id}).
		PlaceholderFormat(squirrel.Dollar).ToSql()
	if err != nil {
		return err
	}

	result, err := s.db.Exec(ctx, query, args...)
	if err != nil {
		return err
	}
	if result.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}
