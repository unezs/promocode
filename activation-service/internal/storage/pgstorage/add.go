package pgstorage

import (
	"context"

	"promo-codes/activation-service/internal/models"

	"github.com/Masterminds/squirrel"
)

func (s *PGStorage) AddActivation(ctx context.Context, a models.Activation) error {
	query, args, err := squirrel.Insert("activations").
		Columns("promo_id", "user_id", "order_id", "discount_percent", "activated_at").
		Values(a.PromoID, a.UserID, a.OrderID, a.DiscountPercent, a.ActivatedAt).
		Suffix("ON CONFLICT (order_id) DO NOTHING").
		PlaceholderFormat(squirrel.Dollar).ToSql()
	if err != nil {
		return err
	}
	_, err = s.db.Exec(ctx, query, args...)
	return err
}
