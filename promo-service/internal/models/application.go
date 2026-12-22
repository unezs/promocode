package models

type ApplyRequest struct {
	Code    string
	UserID  int64
	OrderID int64
}

type ApplyResult struct {
	PromoID         int64
	DiscountPercent int
}
