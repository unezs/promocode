package promoService

import (
	"context"
	"errors"
	"strings"

	"promo-codes/promo-service/internal/models"
)

var (
	ErrInvalidUser  = errors.New("идентификатор покупателя должен быть положительным")
	ErrInvalidOrder = errors.New("идентификатор заказа должен быть положительным")
)

func (s *PromoService) ApplyPromo(ctx context.Context, req models.ApplyRequest) (models.ApplyResult, error) {
	req.Code = strings.TrimSpace(req.Code)
	if req.Code == "" {
		return models.ApplyResult{}, ErrEmptyCode
	}
	if req.UserID <= 0 {
		return models.ApplyResult{}, ErrInvalidUser
	}
	if req.OrderID <= 0 {
		return models.ApplyResult{}, ErrInvalidOrder
	}

	result, err := s.storage.ApplyPromo(ctx, req)
	if err != nil {
		return models.ApplyResult{}, err
	}
	s.clearCache(ctx, req.Code)
	return result, nil
}
