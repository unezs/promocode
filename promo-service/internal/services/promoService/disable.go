package promoService

import (
	"context"
	"log/slog"
)

func (s *PromoService) DisablePromo(ctx context.Context, id int64) error {
	if id <= 0 {
		return ErrInvalidID
	}
	code, err := s.storage.DisablePromo(ctx, id)
	if err != nil {
		return err
	}
	s.cacheMu.Lock()
	defer s.cacheMu.Unlock()
	if err := s.cache.Delete(context.WithoutCancel(ctx), code); err != nil {
		slog.Warn("удаление из Redis", "error", err)
	}
	return nil
}
