package promoService

import (
	"context"
	"strings"
	"time"

	"promo-codes/promo-service/internal/models"
)

func (s *PromoService) CheckPromo(ctx context.Context, code string) (*models.PromoCode, error) {
	code = strings.TrimSpace(code)
	if code == "" {
		return nil, ErrEmptyCode
	}

	promo, err := s.storage.GetPromoByCode(ctx, code)
	if err != nil {
		return nil, err
	}
	if err := checkAvailability(*promo, time.Now()); err != nil {
		return nil, err
	}
	return promo, nil
}
