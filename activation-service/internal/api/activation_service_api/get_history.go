package activation_service_api

import (
	"context"

	pb "promo-codes/activation-service/internal/pb/activation_api"
	pbmodels "promo-codes/activation-service/internal/pb/models"

	"google.golang.org/protobuf/types/known/timestamppb"
)

func (a *ActivationServiceAPI) GetHistory(ctx context.Context, req *pb.GetHistoryRequest) (*pb.GetHistoryResponse, error) {
	history, err := a.service.GetHistory(ctx, req.GetUserId())
	if err != nil {
		return nil, grpcError(err)
	}

	result := make([]*pbmodels.Activation, 0, len(history))
	for _, item := range history {
		result = append(result, &pbmodels.Activation{
			Id:              item.ID,
			PromoId:         item.PromoID,
			UserId:          item.UserID,
			OrderId:         item.OrderID,
			DiscountPercent: int32(item.DiscountPercent),
			ActivatedAt:     timestamppb.New(item.ActivatedAt),
		})
	}
	return &pb.GetHistoryResponse{Activations: result}, nil
}
