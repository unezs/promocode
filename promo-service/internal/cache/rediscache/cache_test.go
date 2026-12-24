package rediscache

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"
	"promo-codes/promo-service/internal/models"
)

// Перехватываем команды до отправки в Redis.
type redisStub struct {
	value string
	ttl   int64
	err   error
}

func (s *redisStub) DialHook(next redis.DialHook) redis.DialHook { return next }
func (s *redisStub) ProcessPipelineHook(next redis.ProcessPipelineHook) redis.ProcessPipelineHook {
	return next
}
func (s *redisStub) ProcessHook(_ redis.ProcessHook) redis.ProcessHook {
	return func(_ context.Context, cmd redis.Cmder) error {
		if s.err != nil {
			return s.err
		}
		args := cmd.Args()
		if args[1] != "promo:SALE" {
			return errors.New("неверный ключ")
		}
		switch cmd.Name() {
		case "get":
			if s.value == "" {
				return redis.Nil
			}
			cmd.(*redis.StringCmd).SetVal(s.value)
		case "set":
			if len(args) != 5 || args[3] != "ex" {
				return errors.New("нет срока хранения в секундах")
			}
			s.value = string(args[2].([]byte))
			s.ttl = args[4].(int64)
		case "del":
			s.value = ""
		default:
			return errors.New("неизвестная команда")
		}
		return nil
	}
}

func TestCache(t *testing.T) {
	ctx := t.Context()
	cache := New("localhost:6379")
	defer cache.Close()
	stub := &redisStub{}
	cache.client.AddHook(stub)
	promo := models.PromoCode{ID: 3, Code: "SALE", DiscountPercent: 25, UsageLimit: 5, IsActive: true, ValidUntil: time.Now().UTC()}
	if err := cache.Set(ctx, promo); err != nil {
		t.Fatal(err)
	}
	if stub.ttl != 30 {
		t.Fatalf("TTL %d вместо 30", stub.ttl)
	}
	got, err := cache.Get(ctx, "SALE")
	if err != nil || got == nil || *got != promo {
		t.Fatalf("чтение %+v, ошибка %v", got, err)
	}
	if err := cache.Delete(ctx, "SALE"); err != nil {
		t.Fatal(err)
	}
	if got, err := cache.Get(ctx, "SALE"); err != nil || got != nil {
		t.Fatalf("после удаления %+v, ошибка %v", got, err)
	}

	stub.value = "{"
	if _, err := cache.Get(ctx, "SALE"); err == nil {
		t.Error("принят повреждённый JSON")
	}
	stub.err = errors.New("redis unavailable")
	if _, err := cache.Get(ctx, "SALE"); !errors.Is(err, stub.err) {
		t.Fatalf("ошибка Redis потеряна: %v", err)
	}
}
