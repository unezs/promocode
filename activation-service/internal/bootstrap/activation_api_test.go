package bootstrap

import (
	"context"
	"testing"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"promo-codes/activation-service/internal/models"
	pb "promo-codes/activation-service/internal/pb/activation_api"
)

type promoStub struct{ request models.ActivateRequest }

func (p *promoStub) ApplyPromo(_ context.Context, r models.ActivateRequest) (models.ActivateResult, error) {
	p.request = r
	return models.ActivateResult{PromoID: 3, DiscountPercent: 15}, nil
}

type historyStub struct{ item models.Activation }

func (s *historyStub) AddActivation(_ context.Context, a models.Activation) error {
	s.item = a
	return nil
}
func (s *historyStub) GetHistory(_ context.Context, id int64) ([]models.Activation, error) {
	if id != s.item.UserID {
		return nil, nil
	}
	return []models.Activation{s.item}, nil
}
func (s *historyStub) GetStats(_ context.Context, id int64) (models.PromoStats, error) {
	if id != s.item.PromoID {
		return models.PromoStats{}, nil
	}
	return models.PromoStats{ActivationCount: 3, UniqueUsers: 2}, nil
}

func TestActivationAPI(t *testing.T) {
	ctx := t.Context()
	client := &promoStub{}
	storage := &historyStub{}
	service := InitActivationService(client, storage)
	api := InitActivationServiceAPI(service)
	result, err := api.ActivatePromo(ctx, &pb.ActivatePromoRequest{Code: " SALE ", UserId: 7, OrderId: 42})
	if err != nil {
		t.Fatal(err)
	}
	want := models.ActivateRequest{Code: "SALE", UserID: 7, OrderID: 42}
	if client.request != want || result.PromoId != 3 || result.DiscountPercent != 15 {
		t.Fatalf("запрос %+v, ответ %v", client.request, result)
	}

	now := time.Now().UTC()
	err = service.AddActivation(ctx, models.Activation{ID: 1, PromoID: 3, UserID: 7, OrderID: 42, DiscountPercent: 15, ActivatedAt: now})
	if err != nil {
		t.Fatal(err)
	}
	history, err := api.GetHistory(ctx, &pb.GetHistoryRequest{UserId: 7})
	if err != nil || len(history.GetActivations()) != 1 {
		t.Fatalf("история %v, ошибка %v", history, err)
	}
	a := history.Activations[0]
	if a.Id != 1 || a.UserId != 7 || a.PromoId != 3 || a.OrderId != 42 || a.DiscountPercent != 15 || !a.ActivatedAt.AsTime().Equal(now) {
		t.Fatalf("активация %v", a)
	}
	empty, err := api.GetHistory(ctx, &pb.GetHistoryRequest{UserId: 8})
	if err != nil || len(empty.Activations) != 0 {
		t.Fatalf("история другого пользователя %v, ошибка %v", empty, err)
	}
	stats, err := api.GetStats(ctx, &pb.GetStatsRequest{PromoId: 3})
	if err != nil || stats.ActivationCount != 3 || stats.UniqueUsers != 2 {
		t.Fatalf("статистика %v, ошибка %v", stats, err)
	}
}

func TestInvalidActivationRequests(t *testing.T) {
	api := InitActivationServiceAPI(InitActivationService(nil, nil))
	ctx := t.Context()
	_, activateErr := api.ActivatePromo(ctx, &pb.ActivatePromoRequest{})
	_, historyErr := api.GetHistory(ctx, &pb.GetHistoryRequest{UserId: -1})
	_, statsErr := api.GetStats(ctx, &pb.GetStatsRequest{})
	for _, err := range []error{activateErr, historyErr, statsErr} {
		if status.Code(err) != codes.InvalidArgument {
			t.Errorf("ожидался InvalidArgument, получено %v", err)
		}
	}
}
