package pgstorage

import (
	"errors"
	"fmt"
	"os"
	"testing"
	"time"

	"promo-codes/promo-service/internal/models"
)

func TestPromoStorage(t *testing.T) {
	dsn := os.Getenv("PROMO_TEST_DSN")
	if dsn == "" {
		t.Skip("для теста PostgreSQL укажите PROMO_TEST_DSN")
	}

	ctx := t.Context()
	storage, err := NewPGStorage(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer storage.Close()

	promo := models.PromoCode{
		Code:            fmt.Sprintf("TEST-%d", time.Now().UnixNano()),
		DiscountPercent: 15,
		ValidUntil:      time.Now().Add(time.Hour).Truncate(time.Second),
		UsageLimit:      5,
	}
	if _, err := storage.GetPromoByCode(ctx, promo.Code); !errors.Is(err, models.ErrNotFound) {
		t.Fatalf("поиск отсутствующего кода: %v", err)
	}

	id, err := storage.CreatePromo(ctx, promo)
	if err != nil {
		t.Fatal(err)
	}
	defer storage.db.Exec(ctx, "DELETE FROM promo_codes WHERE id = $1", id)

	if _, err := storage.CreatePromo(ctx, promo); !errors.Is(err, models.ErrAlreadyExists) {
		t.Fatalf("повторное создание: %v", err)
	}

	got, err := storage.GetPromoByCode(ctx, promo.Code)
	if err != nil {
		t.Fatal(err)
	}
	if got.ID != id || got.Code != promo.Code || got.DiscountPercent != promo.DiscountPercent ||
		!got.ValidUntil.Equal(promo.ValidUntil) || got.UsageLimit != promo.UsageLimit || got.UsedCount != 0 || !got.IsActive {
		t.Fatalf("неверные данные после создания: %+v", got)
	}

	if _, err := storage.DisablePromo(ctx, id); err != nil {
		t.Fatal(err)
	}
	got, err = storage.GetPromoByCode(ctx, promo.Code)
	if err != nil {
		t.Fatal(err)
	}
	if got.IsActive {
		t.Fatal("промокод остался активным")
	}
}
