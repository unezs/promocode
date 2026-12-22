package activation_service_api

import (
	"context"
	"errors"

	"promo-codes/activation-service/internal/models"
	pb "promo-codes/activation-service/internal/pb/activation_api"
	service "promo-codes/activation-service/internal/services/activationService"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (a *ActivationServiceAPI) ActivatePromo(ctx context.Context, req *pb.ActivatePromoRequest) (*pb.ActivatePromoResponse, error) {
	result, err := a.service.ActivatePromo(ctx, models.ActivateRequest{
		Code:    req.GetCode(),
		UserID:  req.GetUserId(),
		OrderID: req.GetOrderId(),
	})
	if err != nil {
		return nil, grpcError(err)
	}
	return &pb.ActivatePromoResponse{
		PromoId:         result.PromoID,
		DiscountPercent: int32(result.DiscountPercent),
	}, nil
}

func grpcError(err error) error {
	if errors.Is(err, service.ErrInvalidPromo) || errors.Is(err, service.ErrEmptyCode) || errors.Is(err, service.ErrInvalidUser) || errors.Is(err, service.ErrInvalidOrder) {
		return status.Error(codes.InvalidArgument, err.Error())
	}
	switch status.Code(err) {
	case codes.NotFound, codes.AlreadyExists, codes.FailedPrecondition, codes.InvalidArgument, codes.Canceled:
		return err
	case codes.Unavailable:
		return status.Error(codes.Unavailable, "сервис промокодов недоступен")
	case codes.DeadlineExceeded:
		return status.Error(codes.DeadlineExceeded, "истекло время ожидания ответа сервиса промокодов")
	default:
		return status.Error(codes.Internal, "внутренняя ошибка сервиса активаций")
	}
}
