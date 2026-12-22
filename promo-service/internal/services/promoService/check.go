package promoService

import (
	"context"
	"log/slog"
	"strings"
	"time"

	"promo-codes/promo-service/internal/models"
)

func (s *PromoService) CheckPromo(ctx context.Context, code string) (*models.PromoCode, error) {
	code = strings.TrimSpace(code)
	if code == "" {
		return nil, ErrEmptyCode
	}

	// Отключение должно удалить ключ после завершения параллельных проверок.
	s.cacheMu.RLock()
	defer s.cacheMu.RUnlock()

	promo, cacheErr := s.cache.Get(ctx, code)
	if cacheErr != nil {
		slog.Warn("чтение из Redis", "error", cacheErr)
	}
	fromCache := cacheErr == nil && promo != nil
	if !fromCache {
		var err error
		promo, err = s.storage.GetPromoByCode(ctx, code)
		if err != nil {
			return nil, err
		}
	}
	if err := checkAvailability(*promo, time.Now()); err != nil {
		return nil, err
	}
	if !fromCache && cacheErr == nil {
		if err := s.cache.Set(ctx, *promo); err != nil {
			slog.Warn("запись в Redis", "error", err)
		}
	}
	return promo, nil
}
