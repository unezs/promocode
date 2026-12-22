package promo_service_api

import (
	"context"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"promo-codes/promo-service/internal/models"
	pb "promo-codes/promo-service/internal/pb/promo_api"
)

func (a *PromoServiceAPI) CreatePromo(ctx context.Context, req *pb.CreatePromoRequest) (*pb.CreatePromoResponse, error) {
	if err := req.GetValidUntil().CheckValid(); err != nil {
		return nil, status.Error(codes.InvalidArgument, "укажите корректную дату окончания")
	}
	id, err := a.service.CreatePromo(ctx, models.PromoCode{
		Code:            req.Code,
		DiscountPercent: int(req.DiscountPercent),
		ValidUntil:      req.ValidUntil.AsTime(),
		UsageLimit:      int(req.UsageLimit),
	})
	if err != nil {
		return nil, grpcError(err)
	}
	return &pb.CreatePromoResponse{PromoId: id}, nil
}
