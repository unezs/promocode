package activation_service_api

import (
	"context"

	pb "promo-codes/activation-service/internal/pb/activation_api"
)

func (a *ActivationServiceAPI) GetStats(ctx context.Context, req *pb.GetStatsRequest) (*pb.GetStatsResponse, error) {
	stats, err := a.service.GetStats(ctx, req.GetPromoId())
	if err != nil {
		return nil, grpcError(err)
	}
	return &pb.GetStatsResponse{
		ActivationCount: stats.ActivationCount,
		UniqueUsers:     stats.UniqueUsers,
	}, nil
}
