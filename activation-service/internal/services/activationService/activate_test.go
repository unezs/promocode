package activationService

import (
	"context"
	"testing"

	"promo-codes/activation-service/internal/models"
)

type testClient struct {
	request models.ActivateRequest
	calls   int
}

func (c *testClient) ApplyPromo(_ context.Context, req models.ActivateRequest) (models.ActivateResult, error) {
	c.calls++
	c.request = req
	return models.ActivateResult{PromoID: 3, DiscountPercent: 20}, nil
}

func TestActivatePromo(t *testing.T) {
	client := &testClient{}
	service := NewActivationService(client, nil)
	req := models.ActivateRequest{Code: " SALE ", UserID: 1, OrderID: 2}
	result, err := service.ActivatePromo(t.Context(), req)
	if err != nil {
		t.Fatal(err)
	}
	req.Code = "SALE"
	if client.calls != 1 || client.request != req {
		t.Fatalf("вызовы Promo Service: %+v", client)
	}
	if result.PromoID != 3 || result.DiscountPercent != 20 {
		t.Fatalf("неверный результат: %+v", result)
	}
}

func TestInvalidRequest(t *testing.T) {
	client := &testClient{}
	service := NewActivationService(client, nil)
	tests := []struct {
		req  models.ActivateRequest
		want error
	}{
		{models.ActivateRequest{Code: "  ", UserID: 1, OrderID: 2}, ErrEmptyCode},
		{models.ActivateRequest{Code: "SALE", UserID: -1, OrderID: 2}, ErrInvalidUser},
		{models.ActivateRequest{Code: "SALE", UserID: 1, OrderID: 0}, ErrInvalidOrder},
	}
	for _, tt := range tests {
		if _, err := service.ActivatePromo(t.Context(), tt.req); err != tt.want {
			t.Errorf("получили %v, ожидали %v", err, tt.want)
		}
	}
	if client.calls != 0 {
		t.Fatal("некорректный запрос отправлен в Promo Service")
	}
}
