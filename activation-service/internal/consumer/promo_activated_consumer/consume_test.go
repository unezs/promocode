package promo_activated_consumer

import (
	"context"
	"errors"
	"testing"
	"time"

	"promo-codes/activation-service/internal/models"
	"promo-codes/activation-service/internal/services/activationService"
	processor "promo-codes/activation-service/internal/services/processors/promo_activated_processor"
)

type testStorage struct {
	activationService.ActivationStorage
	saved    models.Activation
	attempts int
}

func (s *testStorage) AddActivation(_ context.Context, a models.Activation) error {
	s.attempts++
	if s.attempts == 1 {
		return errors.New("база недоступна")
	}
	s.saved = a
	return nil
}

func TestProcess(t *testing.T) {
	storage := &testStorage{}
	service := activationService.NewActivationService(nil, storage)
	consumer := Consumer{processor: processor.NewProcessor(service)}
	data := []byte(`{"order_id":42,"user_id":7,"promo_id":3,"discount_percent":15,"activated_at":"2026-12-22T12:00:00Z"}`)
	if err := consumer.process(t.Context(), data); err != nil {
		t.Fatal(err)
	}
	want := models.Activation{
		OrderID: 42, UserID: 7, PromoID: 3, DiscountPercent: 15,
		ActivatedAt: time.Date(2026, 12, 22, 12, 0, 0, 0, time.UTC),
	}
	if storage.saved != want {
		t.Fatalf("сохранено: %+v", storage.saved)
	}

	if storage.attempts != 2 {
		t.Fatalf("ожидали две попытки, получили %d", storage.attempts)
	}
}

func TestInvalidEvent(t *testing.T) {
	storage := &testStorage{}
	service := activationService.NewActivationService(nil, storage)
	consumer := Consumer{processor: processor.NewProcessor(service)}
	for _, data := range []string{"{", `{"order_id":42}`, `{"order_id":42,"user_id":7,"promo_id":3,"discount_percent":101,"activated_at":"2026-12-22T12:00:00Z"}`} {
		if err := consumer.process(t.Context(), []byte(data)); err != models.ErrInvalidEvent {
			t.Errorf("событие %s: %v", data, err)
		}
	}
	if storage.attempts != 0 {
		t.Fatal("некорректное событие записано в базу")
	}
}
