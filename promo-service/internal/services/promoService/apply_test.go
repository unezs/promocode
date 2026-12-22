package promoService

import (
	"context"
	"testing"

	"promo-codes/promo-service/internal/models"
)

func (s *testStorage) ApplyPromo(_ context.Context, req models.ApplyRequest) (models.ApplyResult, error) {
	if req.Code != s.promo.Code {
		return models.ApplyResult{}, errNotFound
	}
	return models.ApplyResult{PromoID: s.promo.ID, DiscountPercent: s.promo.DiscountPercent}, nil
}

func TestApplyPromo(t *testing.T) {
	storage := &testStorage{promo: models.PromoCode{ID: 1, Code: "SALE", DiscountPercent: 20}}
	cache := &testCache{promo: storage.promo}
	service := NewPromoService(storage, cache)
	ctx := t.Context()
	cases := []struct {
		req  models.ApplyRequest
		want error
	}{
		{models.ApplyRequest{Code: " ", UserID: 1, OrderID: 1}, ErrEmptyCode},
		{models.ApplyRequest{Code: "SALE", OrderID: 1}, ErrInvalidUser},
		{models.ApplyRequest{Code: "SALE", UserID: 1}, ErrInvalidOrder},
		{models.ApplyRequest{Code: "OTHER", UserID: 1, OrderID: 1}, errNotFound},
	}
	for _, tt := range cases {
		if _, err := service.ApplyPromo(ctx, tt.req); err != tt.want {
			t.Errorf("получили %v, ожидали %v", err, tt.want)
		}
	}
	result, err := service.ApplyPromo(ctx, models.ApplyRequest{Code: " SALE ", UserID: 1, OrderID: 1})
	if err != nil {
		t.Fatal(err)
	}
	if result.PromoID != 1 || result.DiscountPercent != 20 || cache.promo.Code != "" {
		t.Fatal("неверная скидка или не сброшен кэш")
	}
}
