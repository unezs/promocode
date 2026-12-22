package pgstorage

import (
	"fmt"
	"os"
	"testing"
	"time"

	"promo-codes/promo-service/internal/models"
)

func TestApplyPromo(t *testing.T) {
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

	order := time.Now().UnixNano()
	create := func(prefix string) models.PromoCode {
		t.Helper()
		p := models.PromoCode{Code: fmt.Sprintf("%s%d", prefix, order), DiscountPercent: 15, UsageLimit: 1, ValidUntil: time.Now().Add(time.Hour)}
		id, err := storage.CreatePromo(ctx, p)
		if err != nil {
			t.Fatal(err)
		}
		p.ID = id
		return p
	}
	p := create("FIRST")
	defer storage.db.Exec(ctx, "DELETE FROM promo_codes WHERE id=$1", p.ID)
	other := create("SECOND")
	defer storage.db.Exec(ctx, "DELETE FROM promo_codes WHERE id=$1", other.ID)
	defer storage.db.Exec(ctx, "DELETE FROM promo_applications WHERE promo_id IN ($1,$2)", p.ID, other.ID)

	type outcome struct {
		req    models.ApplyRequest
		result models.ApplyResult
		err    error
	}
	start := make(chan struct{})
	results := make(chan outcome, 2)
	for i := range 2 {
		go func() {
			<-start
			req := models.ApplyRequest{Code: p.Code, UserID: 1, OrderID: order + int64(i)}
			result, err := storage.ApplyPromo(ctx, req)
			results <- outcome{req, result, err}
		}()
	}
	close(start)
	winner, loser := <-results, <-results
	if winner.err != nil {
		winner, loser = loser, winner
	}
	if winner.err != nil || loser.err != models.ErrLimit {
		t.Fatalf("результаты двух заказов: %v, %v", winner.err, loser.err)
	}
	if winner.result.PromoID != p.ID || winner.result.DiscountPercent != 15 {
		t.Fatal("неверная скидка")
	}

	retry, err := storage.ApplyPromo(ctx, winner.req)
	if err != nil || retry != winner.result {
		t.Fatalf("повтор заказа: %+v, %v", retry, err)
	}
	stored, err := storage.GetPromoByCode(ctx, p.Code)
	if err != nil || stored.UsedCount != 1 {
		t.Fatalf("счётчик: %+v, %v", stored, err)
	}

	changed := winner.req
	changed.UserID++
	if _, err := storage.ApplyPromo(ctx, changed); err != models.ErrOrderConflict {
		t.Fatalf("смена покупателя: %v", err)
	}
	changed = winner.req
	changed.Code = other.Code
	if _, err := storage.ApplyPromo(ctx, changed); err != models.ErrOrderConflict {
		t.Fatalf("смена кода: %v", err)
	}

	// Неудачная попытка не должна занимать номер заказа.
	loser.req.Code = other.Code
	if _, err := storage.ApplyPromo(ctx, loser.req); err != nil {
		t.Fatal(err)
	}
}
