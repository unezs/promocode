package promoService

import "context"

func (s *PromoService) DisablePromo(ctx context.Context, id int64) error {
	if id <= 0 {
		return ErrInvalidID
	}
	return s.storage.DisablePromo(ctx, id)
}
