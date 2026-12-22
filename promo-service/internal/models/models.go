package models

import "time"

type PromoCode struct {
	ID              int64
	Code            string
	DiscountPercent int
	ValidUntil      time.Time
	UsageLimit      int
	UsedCount       int
	IsActive        bool
}

func (promo PromoCode) CheckAvailability(now time.Time) error {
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
