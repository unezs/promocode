package activationService

import (
	"context"
	"errors"
	"strings"

	"promo-codes/activation-service/internal/models"
)

var (
	ErrEmptyCode    = errors.New("промокод не должен быть пустым")
	ErrInvalidUser  = errors.New("идентификатор покупателя должен быть положительным")
	ErrInvalidOrder = errors.New("идентификатор заказа должен быть положительным")
)

func (s *ActivationService) ActivatePromo(ctx context.Context, req models.ActivateRequest) (models.ActivateResult, error) {
	req.Code = strings.TrimSpace(req.Code)
	if req.Code == "" {
		return models.ActivateResult{}, ErrEmptyCode
	}
	if req.UserID <= 0 {
		return models.ActivateResult{}, ErrInvalidUser
	}
	if req.OrderID <= 0 {
		return models.ActivateResult{}, ErrInvalidOrder
	}

	return s.promoClient.ApplyPromo(ctx, req)
}
