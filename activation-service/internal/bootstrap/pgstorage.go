package bootstrap

import (
	"context"
	"net"
	"net/url"
	"os"
	"strconv"

	"promo-codes/activation-service/config"
	"promo-codes/activation-service/internal/storage/pgstorage"
)

func InitPGStorage(ctx context.Context, cfg *config.Config) (*pgstorage.PGStorage, error) {
	if dsn := os.Getenv("DATABASE_URL"); dsn != "" {
		return pgstorage.NewPGStorage(ctx, dsn)
	}
	db := cfg.Database
	conn := url.URL{
		Scheme:   "postgres",
		User:     url.UserPassword(db.Username, db.Password),
		Host:     net.JoinHostPort(db.Host, strconv.Itoa(db.Port)),
		Path:     db.DBName,
		RawQuery: url.Values{"sslmode": {db.SSLMode}}.Encode(),
	}
	return pgstorage.NewPGStorage(ctx, conn.String())
}
