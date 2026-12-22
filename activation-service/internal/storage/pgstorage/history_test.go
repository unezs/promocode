package pgstorage

import (
	"os"
	"testing"
	"time"

	"promo-codes/activation-service/internal/models"
)

func TestHistoryAndStats(t *testing.T) {
	dsn := os.Getenv("ACTIVATION_TEST_DSN")
	if dsn == "" {
		t.Skip("для проверки PostgreSQL укажите ACTIVATION_TEST_DSN")
	}
	ctx := t.Context()
	storage, err := NewPGStorage(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer storage.Close()

	id := time.Now().UnixNano()
	now := time.Now().UTC().Truncate(time.Second)
	rows := []models.Activation{
		{PromoID: id, UserID: id, OrderID: id, DiscountPercent: 15, ActivatedAt: now},
		{PromoID: id, UserID: id + 1, OrderID: id + 1, DiscountPercent: 15, ActivatedAt: now},
		{PromoID: id, UserID: id, OrderID: id + 2, DiscountPercent: 15, ActivatedAt: now.Add(time.Minute)},
		{PromoID: id + 1, UserID: id, OrderID: id + 3, DiscountPercent: 20, ActivatedAt: now},
	}
	for _, row := range rows {
		if err := storage.AddActivation(ctx, row); err != nil {
			t.Fatal(err)
		}
		defer storage.db.Exec(ctx, "DELETE FROM activations WHERE order_id=$1", row.OrderID)
	}
	if err := storage.AddActivation(ctx, rows[0]); err != nil {
		t.Fatal(err)
	}

	history, err := storage.GetHistory(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	if len(history) != 3 || history[0].OrderID != id+2 || history[1].OrderID != id+3 || history[2].OrderID != id {
		t.Fatalf("неверный состав или порядок истории: %+v", history)
	}
	stats, err := storage.GetStats(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	if stats.ActivationCount != 3 || stats.UniqueUsers != 2 {
		t.Fatalf("ожидали 3 активации и 2 покупателей: %+v", stats)
	}

	empty, err := storage.GetHistory(ctx, id+2)
	if err != nil || len(empty) != 0 {
		t.Fatalf("история без активаций: %v, %v", empty, err)
	}
	zero, err := storage.GetStats(ctx, id+2)
	if err != nil || zero != (models.PromoStats{}) {
		t.Fatalf("статистика без активаций: %+v, %v", zero, err)
	}
}
