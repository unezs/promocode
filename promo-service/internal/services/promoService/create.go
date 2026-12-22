package promoService

import (
	"context"
	"strings"
	"time"

	"promo-codes/promo-service/internal/models"
)

func (s *PromoService) CreatePromo(ctx context.Context, promo models.PromoCode) (int64, error) {
	promo.Code = strings.TrimSpace(promo.Code)
	if err := validatePromo(promo, time.Now()); err != nil {
		return 0, err
	}
	return s.storage.CreatePromo(ctx, promo)
}
