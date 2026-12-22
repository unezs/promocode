package bootstrap

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"promo-codes/activation-service/config"
	"promo-codes/activation-service/internal/models"
	pb "promo-codes/activation-service/internal/pb/promo_api"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// Тест создаёт одноразовый промокод в запущенном Promo Service.
func TestActivationWithPromoService(t *testing.T) {
	if os.Getenv("PROMO_INTEGRATION") != "1" {
		t.Skip("для проверки с Promo Service укажите PROMO_INTEGRATION=1")
	}
	cfg, err := config.LoadConfig("../../config.yaml")
	if err != nil {
		t.Fatal(err)
	}
	client, err := InitPromoClient(cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	service := InitActivationService(client, nil)

	conn, err := grpc.NewClient(cfg.PromoService.GRPCAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	id := time.Now().UnixNano()
	code := fmt.Sprintf("TEST-%d", id)
	promo, err := pb.NewPromoServiceClient(conn).CreatePromo(ctx, &pb.CreatePromoRequest{
		Code: code, DiscountPercent: 15, UsageLimit: 1, ValidUntil: timestamppb.New(time.Now().Add(time.Minute)),
	})
	if err != nil {
		t.Fatal(err)
	}

	req := models.ActivateRequest{Code: code, UserID: 1, OrderID: id}
	for range 2 {
		result, err := service.ActivatePromo(ctx, req)
		if err != nil {
			t.Fatal(err)
		}
		if result.PromoID != promo.PromoId || result.DiscountPercent != 15 {
			t.Fatalf("неверный ответ: %+v", result)
		}
	}
	req.UserID++
	if _, err := service.ActivatePromo(ctx, req); status.Code(err) != codes.AlreadyExists {
		t.Fatalf("смена покупателя: %v", err)
	}
	req.OrderID++
	if _, err := service.ActivatePromo(ctx, req); status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("исчерпанный лимит: %v", err)
	}
}
