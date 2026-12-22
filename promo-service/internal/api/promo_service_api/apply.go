package promo_service_api

import (
	"context"

	"promo-codes/promo-service/internal/models"
	pb "promo-codes/promo-service/internal/pb/promo_api"
)

func (a *PromoServiceAPI) ApplyPromo(ctx context.Context, req *pb.ApplyPromoRequest) (*pb.ApplyPromoResponse, error) {
	result, err := a.service.ApplyPromo(ctx, models.ApplyRequest{
		Code:    req.GetCode(),
		UserID:  req.GetUserId(),
		OrderID: req.GetOrderId(),
	})
	if err != nil {
		return nil, grpcError(err)
	}
	return &pb.ApplyPromoResponse{
		PromoId:         result.PromoID,
		DiscountPercent: int32(result.DiscountPercent),
	}, nil
}
