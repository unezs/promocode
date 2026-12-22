package promo_service_api

import (
	"context"
	"errors"
	"log/slog"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"promo-codes/promo-service/internal/models"
	service "promo-codes/promo-service/internal/services/promoService"
)

func grpcError(err error) error {
	switch {
	case errors.Is(err, context.Canceled), errors.Is(err, context.DeadlineExceeded):
		return status.FromContextError(err).Err()
	case errors.Is(err, models.ErrNotFound):
		return status.Error(codes.NotFound, err.Error())
	case errors.Is(err, models.ErrAlreadyExists), errors.Is(err, models.ErrOrderConflict):
		return status.Error(codes.AlreadyExists, err.Error())
	case errors.Is(err, models.ErrDisabled), errors.Is(err, models.ErrExpired), errors.Is(err, models.ErrLimit):
		return status.Error(codes.FailedPrecondition, err.Error())
	case errors.Is(err, service.ErrInvalidUser), errors.Is(err, service.ErrInvalidOrder), errors.Is(err, service.ErrInvalidID), errors.Is(err, service.ErrInvalidDate), errors.Is(err, service.ErrInvalidDiscount),
		errors.Is(err, service.ErrInvalidLimit), errors.Is(err, service.ErrEmptyCode):
		return status.Error(codes.InvalidArgument, err.Error())
	default:
		slog.Error("ошибка обработки запроса", "error", err)
		return status.Error(codes.Internal, "внутренняя ошибка сервиса")
	}
}
