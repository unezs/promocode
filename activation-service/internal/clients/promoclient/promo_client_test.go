package promoclient

import (
	"context"
	"testing"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"promo-codes/activation-service/internal/models"
	pb "promo-codes/activation-service/internal/pb/promo_api"
)

type promoRPC struct{ pb.PromoServiceClient }

func (promoRPC) ApplyPromo(ctx context.Context, r *pb.ApplyPromoRequest, _ ...grpc.CallOption) (*pb.ApplyPromoResponse, error) {
	if _, ok := ctx.Deadline(); !ok {
		return nil, status.Error(codes.Internal, "нет таймаута")
	}
	if r.Code != "SALE" || r.OrderId != 42 || r.UserId != 7 {
		return nil, status.Error(codes.NotFound, "заказ не найден")
	}
	return &pb.ApplyPromoResponse{PromoId: 3, DiscountPercent: 20}, nil
}

func TestApplyPromo(t *testing.T) {
	client := PromoClient{client: promoRPC{}, timeout: time.Second}
	req := models.ActivateRequest{Code: "SALE", OrderID: 42, UserID: 7}
	result, err := client.ApplyPromo(t.Context(), req)
	if err != nil || result.PromoID != 3 || result.DiscountPercent != 20 {
		t.Fatalf("ответ %+v, ошибка %v", result, err)
	}
	req.OrderID = 43
	if _, err := client.ApplyPromo(t.Context(), req); status.Code(err) != codes.NotFound {
		t.Fatalf("потеряна ошибка gRPC: %v", err)
	}
}
