package models

import "time"

type Activation struct {
	ID              int64
	PromoID         int64
	UserID          int64
	OrderID         int64
	DiscountPercent int
	ActivatedAt     time.Time
}

type PromoStats struct {
	ActivationCount int64
	UniqueUsers     int64
}
