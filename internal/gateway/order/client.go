package order

import (
	"context"
	"errors"
	"log/slog"
	"time"

	pb "github.com/Avito-courses/course-go-avito-zxchelik.git/internal/proto"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type Order struct {
	ID        string
	CreatedAt time.Time
}

type Gateway interface {
	ListFrom(ctx context.Context, from time.Time) ([]Order, error)
	Close() error
}

type Client struct {
	conn   *grpc.ClientConn
	client pb.OrdersServiceClient
	log    *slog.Logger
}

func NewClient(ctx context.Context, addr string, log *slog.Logger) (*Client, error) {
	if addr == "" {
		return nil, errors.New("order gateway address is empty")
	}

	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, err
	}
	conn.Connect()

	return &Client{
		conn:   conn,
		client: pb.NewOrdersServiceClient(conn),
		log:    log,
	}, nil
}

func (c *Client) Close() error {
	if c.conn == nil {
		return nil
	}
	return c.conn.Close()
}

func (c *Client) ListFrom(ctx context.Context, from time.Time) ([]Order, error) {
	var ts *timestamppb.Timestamp
	if !from.IsZero() {
		ts = timestamppb.New(from.UTC())
	}

	resp, err := c.client.GetOrders(ctx, &pb.GetOrdersRequest{From: ts})
	if err != nil {
		return nil, err
	}
	if resp == nil || len(resp.Orders) == 0 {
		return nil, nil
	}

	orders := make([]Order, 0, len(resp.Orders))
	for _, o := range resp.Orders {
		if o == nil {
			continue
		}
		createdAt := time.Time{}
		if o.CreatedAt != nil {
			createdAt = o.CreatedAt.AsTime()
		}
		orders = append(orders, Order{
			ID:        o.Id,
			CreatedAt: createdAt,
		})
	}

	return orders, nil
}
