package promoclient

import (
	"context"
	"fmt"
	"time"

	"promo-codes/activation-service/internal/models"
	pb "promo-codes/activation-service/internal/pb/promo_api"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type PromoClient struct {
	conn    *grpc.ClientConn
	client  pb.PromoServiceClient
	timeout time.Duration
}

func NewPromoClient(addr string, timeout time.Duration) (*PromoClient, error) {
	conn, err := grpc.NewClient(addr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		// В Docker Compose параметры gRPC не публикуются через DNS TXT.
		grpc.WithDisableServiceConfig(),
	)
	if err != nil {
		return nil, fmt.Errorf("создание клиента Promo Service: %w", err)
	}
	return &PromoClient{
		conn:    conn,
		client:  pb.NewPromoServiceClient(conn),
		timeout: timeout,
	}, nil
}

func (c *PromoClient) Close() error {
	return c.conn.Close()
}

func (c *PromoClient) ApplyPromo(ctx context.Context, req models.ActivateRequest) (models.ActivateResult, error) {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()

	resp, err := c.client.ApplyPromo(ctx, &pb.ApplyPromoRequest{
		Code:    req.Code,
		UserId:  req.UserID,
		OrderId: req.OrderID,
	})
	if err != nil {
		return models.ActivateResult{}, err
	}
	return models.ActivateResult{
		PromoID:         resp.PromoId,
		DiscountPercent: int(resp.DiscountPercent),
	}, nil
}
