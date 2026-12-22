package promo_service_api

import (
	"context"

	pb "promo-codes/promo-service/internal/pb/promo_api"
)

func (a *PromoServiceAPI) DisablePromo(ctx context.Context, req *pb.DisablePromoRequest) (*pb.DisablePromoResponse, error) {
	if err := a.service.DisablePromo(ctx, req.GetPromoId()); err != nil {
		return nil, grpcError(err)
	}
	return &pb.DisablePromoResponse{}, nil
}
