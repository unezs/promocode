package models

type ActivateRequest struct {
	Code    string
	UserID  int64
	OrderID int64
}

type ActivateResult struct {
	PromoID         int64
	DiscountPercent int
}
