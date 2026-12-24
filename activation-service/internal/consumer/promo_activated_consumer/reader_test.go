package promo_activated_consumer

import (
	"context"
	"testing"

	"github.com/segmentio/kafka-go"
	"promo-codes/activation-service/internal/models"
)

type testReader struct {
	messages  []kafka.Message
	committed []int64
	closed    bool
	cancel    context.CancelFunc
}

func (r *testReader) FetchMessage(context.Context) (kafka.Message, error) {
	if len(r.messages) == 0 {
		r.cancel()
		return kafka.Message{}, context.Canceled
	}
	m := r.messages[0]
	r.messages = r.messages[1:]
	return m, nil
}
func (r *testReader) CommitMessages(_ context.Context, msgs ...kafka.Message) error {
	for _, m := range msgs {
		r.committed = append(r.committed, m.Offset)
	}
	return nil
}
func (r *testReader) Close() error { r.closed = true; return nil }

type orderHandler struct {
	orders []int64
	cancel context.CancelFunc
}

func (h *orderHandler) Handle(_ context.Context, event models.PromoActivated) error {
	h.orders = append(h.orders, event.OrderID)
	if event.OrderID == 43 {
		h.cancel()
		return context.Canceled
	}
	return nil
}

func TestCommitAfterProcessing(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	reader := &testReader{cancel: cancel, messages: []kafka.Message{
		{Offset: 1, Value: []byte("{")},
		{Offset: 2, Value: []byte(`{"order_id":42}`)},
		{Offset: 3, Value: []byte(`{"order_id":43}`)},
	}}
	handler := &orderHandler{cancel: cancel}
	consumer := Consumer{reader: reader, processor: handler}
	consumer.Consume(ctx)
	if !reader.closed {
		t.Error("чтение Kafka не закрыто")
	}
	if len(handler.orders) != 2 || handler.orders[0] != 42 || handler.orders[1] != 43 {
		t.Fatalf("заказы %v", handler.orders)
	}
	// Повреждённое сообщение пропускаем, прерванную запись не подтверждаем.
	if len(reader.committed) != 2 || reader.committed[0] != 1 || reader.committed[1] != 2 {
		t.Fatalf("подтверждены позиции %v", reader.committed)
	}
}
