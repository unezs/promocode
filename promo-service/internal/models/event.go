package models

import "time"

type PromoActivated struct {
	OrderID         int64     `json:"order_id"`
	UserID          int64     `json:"user_id"`
	PromoID         int64     `json:"promo_id"`
	DiscountPercent int       `json:"discount_percent"`
	ActivatedAt     time.Time `json:"activated_at"`
}
