package pgstorage

import (
	"context"
	"errors"
	"time"

	"promo-codes/promo-service/internal/models"

	"github.com/jackc/pgx/v5"
)

func (s *PGStorage) ApplyPromo(ctx context.Context, req models.ApplyRequest) (models.ApplyResult, error) {
	var result models.ApplyResult
	err := pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		// Второй заказ дождётся изменения счётчика первым заказом.
		var promo models.PromoCode
		err := tx.QueryRow(ctx, `
			SELECT id, discount_percent, valid_until, usage_limit, used_count, is_active
			FROM promo_codes WHERE code = $1 FOR UPDATE`, req.Code).Scan(
			&promo.ID, &promo.DiscountPercent, &promo.ValidUntil, &promo.UsageLimit, &promo.UsedCount, &promo.IsActive)
		if errors.Is(err, pgx.ErrNoRows) {
			return models.ErrNotFound
		}
		if err != nil {
			return err
		}

		// Повтор заказа должен вернуть прежнюю скидку даже после исчерпания лимита.
		tag, err := tx.Exec(ctx, `
			INSERT INTO promo_applications (order_id, user_id, promo_id, discount_percent)
			VALUES ($1, $2, $3, $4) ON CONFLICT (order_id) DO NOTHING`,
			req.OrderID, req.UserID, promo.ID, promo.DiscountPercent)
		if err != nil {
			return err
		}
		result.PromoID = promo.ID
		if tag.RowsAffected() == 0 {
			err = tx.QueryRow(ctx, `
			SELECT discount_percent FROM promo_applications
			WHERE order_id = $1 AND user_id = $2 AND promo_id = $3`,
				req.OrderID, req.UserID, promo.ID).Scan(&result.DiscountPercent)
			if errors.Is(err, pgx.ErrNoRows) {
				return models.ErrOrderConflict
			}
			return err
		}

		if err := promo.CheckAvailability(time.Now()); err != nil {
			return err
		}
		result.DiscountPercent = promo.DiscountPercent
		_, err = tx.Exec(ctx, "UPDATE promo_codes SET used_count = used_count + 1 WHERE id = $1", promo.ID)
		return err
	})
	if err != nil {
		return models.ApplyResult{}, err
	}
	return result, nil
}
