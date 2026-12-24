package bootstrap

import (
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"promo-codes/activation-service/config"
	"promo-codes/activation-service/internal/models"
	"testing"
	"time"
)

func TestClosedPromoClient(t *testing.T) {
	cfg := &config.Config{}
	cfg.PromoService.GRPCAddr = "127.0.0.1:50051"
	cfg.PromoService.Timeout = time.Second
	client, err := InitPromoClient(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if err := client.Close(); err != nil {
		t.Fatal(err)
	}
	_, err = client.ApplyPromo(t.Context(), models.ActivateRequest{Code: "SALE", UserID: 7, OrderID: 42})
	if status.Code(err) != codes.Canceled {
		t.Fatalf("вызов после закрытия соединения: %v", err)
	}
}
