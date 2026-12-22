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

	ErrDisabled = errors.New("промокод отключён")
	ErrExpired  = errors.New("срок действия промокода истёк")
	ErrLimit    = errors.New("лимит активаций исчерпан")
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

func checkAvailability(promo models.PromoCode, now time.Time) error {
	if !promo.IsActive {
		return ErrDisabled
	}
	if !now.Before(promo.ValidUntil) {
		return ErrExpired
	}
	if promo.UsedCount >= promo.UsageLimit {
		return ErrLimit
	}
	return nil
}
