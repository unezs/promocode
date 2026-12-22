package bootstrap

import (
	"os"

	"promo-codes/promo-service/config"
	"promo-codes/promo-service/internal/cache/rediscache"
)

func InitRedis(cfg *config.Config) *rediscache.Cache {
	addr := os.Getenv("REDIS_ADDR")
	if addr == "" {
		addr = cfg.RedisAddr
	}
	return rediscache.New(addr)
}
