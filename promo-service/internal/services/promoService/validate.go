package promoService

import (
	"errors"
	"time"

	"promo-codes/promo-service/internal/models"
)

var (
	ErrEmptyCode       = errors.New("промокод не должен быть пустым")
	ErrInvalidDiscount = errors.New("скидка должна быть от 1 до 100 процентов")
	ErrInvalidLimit    = errors.New("лимит активаций должен быть положительным")
	ErrInvalidDate     = errors.New("дата окончания должна быть в будущем")
	ErrInvalidID       = errors.New("идентификатор промокода должен быть положительным")
)

func validatePromo(promo models.PromoCode, now time.Time) error {
	if promo.Code == "" {
		return ErrEmptyCode
	}
	if promo.DiscountPercent < 1 || promo.DiscountPercent > 100 {
		return ErrInvalidDiscount
	}
	if promo.UsageLimit <= 0 {
		return ErrInvalidLimit
	}
	if !promo.ValidUntil.After(now) {
		return ErrInvalidDate
	}
	return nil
}
