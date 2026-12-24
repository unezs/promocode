package activation_service_api

import (
	"errors"
	"testing"

	service "promo-codes/activation-service/internal/services/activationService"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestGRPCError(t *testing.T) {
	tests := []struct {
		err  error
		want codes.Code
	}{
		{service.ErrInvalidOrder, codes.InvalidArgument},
		{service.ErrInvalidUser, codes.InvalidArgument},
		{service.ErrEmptyCode, codes.InvalidArgument},
		{status.Error(codes.NotFound, "промокод не найден"), codes.NotFound},
		{status.Error(codes.AlreadyExists, "заказ уже обработан"), codes.AlreadyExists},
		{status.Error(codes.FailedPrecondition, "лимит исчерпан"), codes.FailedPrecondition},
		{status.Error(codes.Unavailable, "connection refused"), codes.Unavailable},
		{status.Error(codes.DeadlineExceeded, "timeout"), codes.DeadlineExceeded},
		{errors.New("неизвестная ошибка"), codes.Internal},
	}
	for _, tt := range tests {
		if got := status.Code(grpcError(tt.err)); got != tt.want {
			t.Errorf("%v: получили %v, ожидали %v", tt.err, got, tt.want)
		}
	}
}
