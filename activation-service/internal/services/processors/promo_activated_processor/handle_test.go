package promo_activated_processor

import (
	"context"
	"errors"
	"testing"
	"time"

	"promo-codes/activation-service/internal/models"
)

type testStorage struct {
	saved models.Activation
	err   error
}

func (s *testStorage) AddActivation(_ context.Context, a models.Activation) error {
	s.saved = a
	return s.err
}

func TestHandle(t *testing.T) {
	storage := &testStorage{}
	processor := NewProcessor(storage)
	data := []byte(`{"order_id":42,"user_id":7,"promo_id":3,"discount_percent":15,"activated_at":"2026-12-22T12:00:00Z"}`)
	if err := processor.Handle(t.Context(), data); err != nil {
		t.Fatal(err)
	}
	want := models.Activation{
		OrderID: 42, UserID: 7, PromoID: 3, DiscountPercent: 15,
		ActivatedAt: time.Date(2026, 12, 22, 12, 0, 0, 0, time.UTC),
	}
	if storage.saved != want {
		t.Fatalf("сохранено: %+v", storage.saved)
	}

	storage.err = errors.New("база недоступна")
	if err := processor.Handle(t.Context(), data); err != storage.err {
		t.Fatalf("ожидали ошибку хранилища, получили %v", err)
	}
}

func TestInvalidEvent(t *testing.T) {
	storage := &testStorage{}
	processor := NewProcessor(storage)
	for _, data := range []string{"{", `{"order_id":42}`, `{"order_id":42,"user_id":7,"promo_id":3,"discount_percent":101,"activated_at":"2026-12-22T12:00:00Z"}`} {
		if err := processor.Handle(t.Context(), []byte(data)); err != ErrInvalidEvent {
			t.Errorf("событие %s: %v", data, err)
		}
	}
	if storage.saved.OrderID != 0 {
		t.Fatal("некорректное событие записано в базу")
	}
}
