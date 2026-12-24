package promoService

import (
	"testing"
	"time"

	"promo-codes/promo-service/internal/models"
)

func TestCheckAvailability(t *testing.T) {
	now := time.Date(2026, 12, 21, 12, 0, 0, 0, time.UTC)
	later := now.Add(time.Hour)

	tests := []struct {
		name       string
		active     bool
		validUntil time.Time
		used       int
		want       error
	}{
		{"осталась одна активация", true, later, 4, nil},
		{"промокод отключён", false, later, 0, models.ErrDisabled},
		{"срок истёк", true, now.Add(-time.Second), 0, models.ErrExpired},
		{"момент окончания", true, now, 0, models.ErrExpired},
		{"лимит достигнут", true, later, 5, models.ErrLimit},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			promo := models.PromoCode{
				IsActive:   tt.active,
				ValidUntil: tt.validUntil,
				UsageLimit: 5,
				UsedCount:  tt.used,
			}
			if got := promo.CheckAvailability(now); got != tt.want {
				t.Fatalf("получили %v, ожидали %v", got, tt.want)
			}
		})
	}
}
