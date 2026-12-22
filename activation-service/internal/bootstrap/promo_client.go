package bootstrap

import (
	"promo-codes/activation-service/config"
	"promo-codes/activation-service/internal/clients/promoclient"
)

func InitPromoClient(cfg *config.Config) (*promoclient.PromoClient, error) {
	return promoclient.NewPromoClient(cfg.PromoService.GRPCAddr, cfg.PromoService.Timeout)
}
