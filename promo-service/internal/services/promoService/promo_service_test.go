package promoService

import (
	"context"
	"errors"
	"testing"
	"time"

	"promo-codes/promo-service/internal/models"
)

var errNotFound = errors.New("промокод не найден")

type testStorage struct {
	reads int
	promo models.PromoCode
}

func (s *testStorage) CreatePromo(_ context.Context, promo models.PromoCode) (int64, error) {
	promo.ID = 7
	promo.IsActive = true
	s.promo = promo
	return promo.ID, nil
}

func (s *testStorage) GetPromoByCode(_ context.Context, code string) (*models.PromoCode, error) {
	s.reads++
	if code != s.promo.Code {
		return nil, errNotFound
	}
	return &s.promo, nil
}

func (s *testStorage) DisablePromo(_ context.Context, id int64) (string, error) {
	if id != s.promo.ID {
		return "", errNotFound
	}
	s.promo.IsActive = false
	return s.promo.Code, nil
}

func TestPromoService(t *testing.T) {
	ctx := t.Context()
	storage := &testStorage{}
	service := NewPromoService(storage, &testCache{})
	id, err := service.CreatePromo(ctx, models.PromoCode{
		Code:            " SALE ",
		DiscountPercent: 100,
		UsageLimit:      1,
		ValidUntil:      time.Now().Add(time.Hour),
	})
	if err != nil {
		t.Fatal(err)
	}

	promo, err := service.CheckPromo(ctx, " SALE")
	if err != nil {
		t.Fatal(err)
	}
	if promo.Code != "SALE" || promo.ID != id || promo.DiscountPercent != 100 || storage.promo.UsedCount != 0 {
		t.Fatalf("неверные данные после проверки: %+v", promo)
	}
	if err := service.DisablePromo(ctx, id); err != nil {
		t.Fatal(err)
	}
	if _, err := service.CheckPromo(ctx, "SALE"); !errors.Is(err, models.ErrDisabled) {
		t.Fatalf("после отключения ожидали models.ErrDisabled, получили %v", err)
	}
	if _, err := service.CheckPromo(ctx, "OTHER"); !errors.Is(err, errNotFound) {
		t.Fatalf("ожидали ошибку хранилища, получили %v", err)
	}
}

func TestInvalidPromo(t *testing.T) {
	ctx := t.Context()
	storage := &testStorage{}
	service := NewPromoService(storage, &testCache{})
	now := time.Now()
	later := now.Add(time.Hour)
	tests := []struct {
		code     string
		discount int
		limit    int
		until    time.Time
		want     error
	}{
		{"  ", 10, 1, later, ErrEmptyCode},
		{"SALE", 0, 1, later, ErrInvalidDiscount},
		{"SALE", 101, 1, later, ErrInvalidDiscount},
		{"SALE", 10, 0, later, ErrInvalidLimit},
		{"SALE", 10, 1, now, ErrInvalidDate},
	}
	for _, tt := range tests {
		_, err := service.CreatePromo(ctx, models.PromoCode{
			Code: tt.code, DiscountPercent: tt.discount, UsageLimit: tt.limit, ValidUntil: tt.until,
		})
		if !errors.Is(err, tt.want) {
			t.Errorf("ожидали %v, получили %v", tt.want, err)
		}
	}
	if storage.promo.ID != 0 {
		t.Error("некорректный промокод записан в хранилище")
	}
	if _, err := service.CheckPromo(ctx, "  "); !errors.Is(err, ErrEmptyCode) {
		t.Errorf("пустой код: %v", err)
	}
	if err := service.DisablePromo(ctx, 0); !errors.Is(err, ErrInvalidID) {
		t.Errorf("нулевой ID: %v", err)
	}
}
