package promoService

import (
	"errors"
	"time"

	"promo-codes/promo-service/internal/models"
)

var (
	ErrDisabled = errors.New("промокод отключён")
	ErrExpired  = errors.New("срок действия промокода истёк")
	ErrLimit    = errors.New("лимит активаций исчерпан")
)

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
