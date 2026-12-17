package exchanger

import (
	"context"
	"fmt"
	"time"

	"github.com/Polikarpov00/proto-exchange/exchange"
	"github.com/shopspring/decimal"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

const callTimeout = 3 * time.Second

type Client struct {
	conn *grpc.ClientConn
	api  exchange.ExchangeServiceClient
}

func New(addr string) (*Client, error) {
	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, fmt.Errorf("create grpc client: %w", err)
	}
	return &Client{conn: conn, api: exchange.NewExchangeServiceClient(conn)}, nil
}

func (c *Client) Close() error {
	return c.conn.Close()
}

func (c *Client) GetRates(ctx context.Context) (map[string]decimal.Decimal, error) {
	ctx, cancel := context.WithTimeout(ctx, callTimeout)
	defer cancel()

	resp, err := c.api.GetExchangeRates(ctx, &exchange.Empty{})
	if err != nil {
		return nil, fmt.Errorf("grpc GetExchangeRates: %w", err)
	}

	rates := make(map[string]decimal.Decimal, len(resp.GetRates()))
	for currency, rate := range resp.GetRates() {
		rates[currency] = decimal.NewFromFloat(rate)
	}
	return rates, nil
}
