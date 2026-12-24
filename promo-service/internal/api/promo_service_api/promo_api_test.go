package promo_service_api

import (
	"context"
	"errors"
	"testing"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
	"promo-codes/promo-service/internal/models"
	pb "promo-codes/promo-service/internal/pb/promo_api"
)

type promoStub struct {
	promo    models.PromoCode
	request  models.ApplyRequest
	disabled int64
	err      error
}

func (s *promoStub) CreatePromo(_ context.Context, p models.PromoCode) (int64, error) {
	s.promo = p
	return 3, s.err
}
func (s *promoStub) CheckPromo(_ context.Context, code string) (*models.PromoCode, error) {
	if code != s.promo.Code {
		return nil, models.ErrNotFound
	}
	return &s.promo, nil
}
func (s *promoStub) ApplyPromo(_ context.Context, r models.ApplyRequest) (models.ApplyResult, error) {
	s.request = r
	return models.ApplyResult{PromoID: 3, DiscountPercent: s.promo.DiscountPercent}, s.err
}
func (s *promoStub) DisablePromo(_ context.Context, id int64) error { s.disabled = id; return s.err }

func TestPromoAPI(t *testing.T) {
	ctx := t.Context()
	stub := &promoStub{}
	api := NewPromoServiceAPI(stub)
	until := time.Date(2030, 12, 31, 0, 0, 0, 0, time.UTC)
	created, err := api.CreatePromo(ctx, &pb.CreatePromoRequest{Code: "SALE", DiscountPercent: 25, UsageLimit: 5, ValidUntil: timestamppb.New(until)})
	want := models.PromoCode{Code: "SALE", DiscountPercent: 25, UsageLimit: 5, ValidUntil: until}
	if err != nil || created.PromoId != 3 || stub.promo != want {
		t.Fatalf("создание %+v, ошибка %v", stub.promo, err)
	}

	checked, err := api.CheckPromo(ctx, &pb.CheckPromoRequest{Code: "SALE"})
	if err != nil || checked.DiscountPercent != 25 || !checked.ValidUntil.AsTime().Equal(until) {
		t.Fatalf("проверка %v, ошибка %v", checked, err)
	}

	applied, err := api.ApplyPromo(ctx, &pb.ApplyPromoRequest{Code: "SALE", UserId: 7, OrderId: 42})
	req := models.ApplyRequest{Code: "SALE", UserID: 7, OrderID: 42}
	if err != nil || stub.request != req || applied.PromoId != 3 || applied.DiscountPercent != 25 {
		t.Fatalf("применение %v, ошибка %v", applied, err)
	}

	if _, err := api.DisablePromo(ctx, &pb.DisablePromoRequest{PromoId: 3}); err != nil || stub.disabled != 3 {
		t.Fatalf("отключение %d, ошибка %v", stub.disabled, err)
	}
}

func TestPromoAPIErrors(t *testing.T) {
	ctx := t.Context()
	stub := &promoStub{err: models.ErrAlreadyExists}
	api := NewPromoServiceAPI(stub)
	if _, err := api.CreatePromo(ctx, &pb.CreatePromoRequest{}); status.Code(err) != codes.InvalidArgument {
		t.Errorf("нет даты: %v", err)
	}
	if _, err := api.CreatePromo(ctx, &pb.CreatePromoRequest{ValidUntil: timestamppb.Now()}); status.Code(err) != codes.AlreadyExists {
		t.Errorf("дубликат: %v", err)
	}
	if _, err := api.CheckPromo(ctx, &pb.CheckPromoRequest{Code: "UNKNOWN"}); status.Code(err) != codes.NotFound {
		t.Errorf("неизвестный код: %v", err)
	}
	stub.err = models.ErrLimit
	if _, err := api.ApplyPromo(ctx, &pb.ApplyPromoRequest{}); status.Code(err) != codes.FailedPrecondition {
		t.Errorf("исчерпан лимит: %v", err)
	}
	stub.err = errors.New("database error")
	if _, err := api.DisablePromo(ctx, &pb.DisablePromoRequest{PromoId: 3}); status.Code(err) != codes.Internal || status.Convert(err).Message() == stub.err.Error() {
		t.Errorf("ошибка базы: %v", err)
	}
}
