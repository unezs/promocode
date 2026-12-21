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
