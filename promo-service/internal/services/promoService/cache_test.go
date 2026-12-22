package promoService

import (
	"context"
	"errors"
	"testing"
	"time"

	"promo-codes/promo-service/internal/models"
)

type testCache struct {
	promo models.PromoCode
	err   error
}

func (c *testCache) Get(_ context.Context, code string) (*models.PromoCode, error) {
	if c.err != nil {
		return nil, c.err
	}
	if c.promo.Code != code {
		return nil, nil
	}
	return &c.promo, nil
}

func (c *testCache) Set(_ context.Context, promo models.PromoCode) error {
	c.promo = promo
	return nil
}

func (c *testCache) Delete(_ context.Context, code string) error {
	if c.promo.Code == code {
		c.promo = models.PromoCode{}
	}
	return c.err
}

func TestPromoCache(t *testing.T) {
	ctx := t.Context()
	storage := &testStorage{promo: models.PromoCode{
		ID: 1, Code: "SALE", IsActive: true, ValidUntil: time.Now().Add(time.Hour), UsageLimit: 5,
	}}
	cache := &testCache{}
	service := NewPromoService(storage, cache)

	if _, err := service.CheckPromo(ctx, "SALE"); err != nil {
		t.Fatal(err)
	}
	if cache.promo.Code != "SALE" {
		t.Fatal("промокод не попал в кэш")
	}
	if _, err := service.CheckPromo(ctx, "SALE"); err != nil {
		t.Fatal(err)
	}
	if storage.reads != 1 {
		t.Fatalf("обращений к базе: %d, ожидали одно", storage.reads)
	}

	cache.promo.ValidUntil = time.Now().Add(-time.Minute)
	if _, err := service.CheckPromo(ctx, "SALE"); !errors.Is(err, models.ErrExpired) {
		t.Fatalf("истёкший код в кэше: %v", err)
	}
	if err := service.DisablePromo(ctx, 1); err != nil {
		t.Fatal(err)
	}
	if cache.promo.Code != "" {
		t.Fatal("отключённый код остался в кэше")
	}
}

func TestRedisUnavailable(t *testing.T) {
	ctx := t.Context()
	storage := &testStorage{promo: models.PromoCode{
		ID: 1, Code: "SALE", IsActive: true, ValidUntil: time.Now().Add(time.Hour), UsageLimit: 5,
	}}
	service := NewPromoService(storage, &testCache{err: errors.New("Redis недоступен")})
	if _, err := service.CheckPromo(ctx, "SALE"); err != nil {
		t.Fatal(err)
	}
	if err := service.DisablePromo(ctx, 1); err != nil {
		t.Fatal(err)
	}
	if _, err := service.CheckPromo(ctx, "SALE"); !errors.Is(err, models.ErrDisabled) {
		t.Fatalf("ожидали отключённый код: %v", err)
	}
}
