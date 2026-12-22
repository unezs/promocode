package promo_service_api

import (
	"context"

	"google.golang.org/protobuf/types/known/timestamppb"
	pb "promo-codes/promo-service/internal/pb/promo_api"
)

func (a *PromoServiceAPI) CheckPromo(ctx context.Context, req *pb.CheckPromoRequest) (*pb.CheckPromoResponse, error) {
	promo, err := a.service.CheckPromo(ctx, req.GetCode())
	if err != nil {
		return nil, grpcError(err)
	}
	return &pb.CheckPromoResponse{
		DiscountPercent: int32(promo.DiscountPercent),
		ValidUntil:      timestamppb.New(promo.ValidUntil),
	}, nil
}
