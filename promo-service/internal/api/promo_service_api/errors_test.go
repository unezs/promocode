package promo_service_api

import (
	"context"
	"testing"

	"promo-codes/promo-service/internal/models"
	service "promo-codes/promo-service/internal/services/promoService"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestGRPCError(t *testing.T) {
	tests := []struct {
		err  error
		want codes.Code
	}{
		{models.ErrNotFound, codes.NotFound},
		{models.ErrAlreadyExists, codes.AlreadyExists},
		{service.ErrDisabled, codes.FailedPrecondition},
		{service.ErrInvalidDiscount, codes.InvalidArgument},
		{context.DeadlineExceeded, codes.DeadlineExceeded},
	}
	for _, tt := range tests {
		if got := status.Code(grpcError(tt.err)); got != tt.want {
			t.Errorf("%v: получили %v, ожидали %v", tt.err, got, tt.want)
		}
	}
}
