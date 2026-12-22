package rediscache

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"promo-codes/promo-service/internal/models"

	"github.com/redis/go-redis/v9"
)

type Cache struct {
	client *redis.Client
}

func New(addr string) *Cache {
	return &Cache{client: redis.NewClient(&redis.Options{
		Addr:         addr,
		MaxRetries:   -1,
		DialTimeout:  300 * time.Millisecond,
		ReadTimeout:  300 * time.Millisecond,
		WriteTimeout: 300 * time.Millisecond,
	})}
}

func (c *Cache) Close() error {
	return c.client.Close()
}

func (c *Cache) Get(ctx context.Context, code string) (*models.PromoCode, error) {
	data, err := c.client.Get(ctx, "promo:"+code).Bytes()
	if errors.Is(err, redis.Nil) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	var promo models.PromoCode
	if err := json.Unmarshal(data, &promo); err != nil {
		return nil, err
	}
	return &promo, nil
}

func (c *Cache) Set(ctx context.Context, promo models.PromoCode) error {
	data, err := json.Marshal(promo)
	if err != nil {
		return err
	}
	return c.client.Set(ctx, "promo:"+promo.Code, data, 30*time.Second).Err()
}

func (c *Cache) Delete(ctx context.Context, code string) error {
	return c.client.Del(ctx, "promo:"+code).Err()
}
