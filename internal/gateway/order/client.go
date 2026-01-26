package order

import (
	"context"
	"errors"
	"github.com/Avito-courses/course-go-avito-zxchelik.git/pkg/proto"
	"log/slog"
	"sync"
	"time"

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
	conn        *grpc.ClientConn
	client      proto.OrdersServiceClient
	log         *slog.Logger
	connectOnce sync.Once
	connectErr  error
}

func NewClient(ctx context.Context, addr string, log *slog.Logger) (*Client, error) {
	if addr == "" {
		return nil, errors.New("order gateway address is empty")
	}

	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, err
	}

	return &Client{
		conn:   conn,
		client: proto.NewOrdersServiceClient(conn),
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
	if err := c.ensureConnected(); err != nil {
		return nil, err
	}

	var ts *timestamppb.Timestamp
	if !from.IsZero() {
		ts = timestamppb.New(from.UTC())
	}

	resp, err := c.client.GetOrders(ctx, &proto.GetOrdersRequest{From: ts})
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

func (c *Client) GetStatus(ctx context.Context, orderID string) (string, error) {
	if orderID == "" {
		return "", errors.New("order_id is empty")
	}
	if err := c.ensureConnected(); err != nil {
		return "", err
	}

	resp, err := c.client.GetOrderById(ctx, &proto.GetOrderByIdRequest{Id: orderID})
	if err != nil {
		return "", err
	}
	if resp == nil || resp.Order == nil {
		return "", errors.New("order not found")
	}
	if resp.Order.Status == "" {
		return "", errors.New("order status is empty")
	}
	return resp.Order.Status, nil
}

func (c *Client) ensureConnected() error {
	if c.conn == nil {
		return errors.New("order gateway connection is nil")
	}
	c.connectOnce.Do(func() {
		c.connectErr = c.conn.Connect()
	})
	return c.connectErr
}
