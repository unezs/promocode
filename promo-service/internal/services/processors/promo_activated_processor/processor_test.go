package promo_activated_processor

import (
	"context"
	"errors"
	"testing"

	"promo-codes/promo-service/internal/models"
)

type testStorage struct {
	pending []models.PromoActivated
}

func (s *testStorage) PendingEvents(context.Context) ([]models.PromoActivated, error) {
	return s.pending, nil
}

func (s *testStorage) MarkPublished(_ context.Context, orderID int64) error {
	if len(s.pending) == 0 || s.pending[0].OrderID != orderID {
		return errors.New("неверный номер заказа")
	}
	s.pending = s.pending[1:]
	return nil
}

type testProducer struct {
	failOrder int64
	sent      []int64
}

func (p *testProducer) Publish(_ context.Context, event models.PromoActivated) error {
	if event.OrderID == p.failOrder {
		return errors.New("Kafka недоступна")
	}
	p.sent = append(p.sent, event.OrderID)
	return nil
}

func TestRetryPendingEvents(t *testing.T) {
	storage := &testStorage{pending: []models.PromoActivated{{OrderID: 1}, {OrderID: 2}}}
	producer := &testProducer{failOrder: 2}
	processor := NewProcessor(storage, producer)

	if err := processor.sendPending(t.Context()); err == nil {
		t.Fatal("ожидали ошибку отправки")
	}
	if len(storage.pending) != 1 || storage.pending[0].OrderID != 2 {
		t.Fatal("в очереди должен остаться второй заказ")
	}

	producer.failOrder = 0
	if err := processor.sendPending(t.Context()); err != nil {
		t.Fatal(err)
	}
	if len(storage.pending) != 0 {
		t.Fatal("очередь не пуста")
	}
	if len(producer.sent) != 2 || producer.sent[0] != 1 || producer.sent[1] != 2 {
		t.Fatalf("отправленные заказы: %v", producer.sent)
	}
}
