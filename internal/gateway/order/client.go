package order

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"sync"
	"time"

	"github.com/Avito-courses/course-go-avito-zxchelik.git/pkg/proto"
	"github.com/prometheus/client_golang/prometheus"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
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

type RetryConfig struct {
	Enabled     bool
	MaxAttempts int
	BaseDelay   time.Duration
	MaxDelay    time.Duration
}

type Client struct {
	conn           *grpc.ClientConn
	client         proto.OrdersServiceClient
	log            *slog.Logger
	retry          RetryConfig
	retriesCounter *prometheus.CounterVec
	connectOnce    sync.Once
	connectErr     error
}

func NewClient(addr string, log *slog.Logger, retry RetryConfig) (*Client, error) {
	if addr == "" {
		return nil, errors.New("order gateway address is empty")
	}

	if log == nil {
		log = slog.Default()
	}

	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, err
	}

	registerMetrics()

	return &Client{
		conn:           conn,
		client:         proto.NewOrdersServiceClient(conn),
		log:            log,
		retry:          normalizeRetry(retry),
		retriesCounter: gatewayRetriesTotal,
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

	var resp *proto.GetOrdersResponse
	err := c.callWithRetry(ctx, "GetOrders", func(ctx context.Context) error {
		var callErr error
		resp, callErr = c.client.GetOrders(ctx, &proto.GetOrdersRequest{From: ts})
		return callErr
	})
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

	var resp *proto.GetOrderByIdResponse
	err := c.callWithRetry(ctx, "GetOrderById", func(ctx context.Context) error {
		var callErr error
		resp, callErr = c.client.GetOrderById(ctx, &proto.GetOrderByIdRequest{Id: orderID})
		return callErr
	})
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
		c.conn.Connect()
		c.connectErr = nil
	})
	return c.connectErr
}

func (c *Client) callWithRetry(ctx context.Context, method string, call func(context.Context) error) error {
	if call == nil {
		return nil
	}
	cfg := normalizeRetry(c.retry)
	if !cfg.Enabled || cfg.MaxAttempts <= 1 {
		return call(ctx)
	}

	var retries int
	for {
		err := call(ctx)
		if err == nil {
			return nil
		}
		if ctx != nil && ctx.Err() != nil {
			return err
		}
		if !isRetryable(err) || retries >= cfg.MaxAttempts-1 {
			return err
		}
		retries++
		c.logRetry(method, retries, err, cfg)
		c.incRetryMetric(method)
		delay := backoffDelay(cfg.BaseDelay, cfg.MaxDelay, retries)
		if waitErr := wait(ctx, delay); waitErr != nil {
			return waitErr
		}
	}
}

func (c *Client) logRetry(method string, attempt int, err error, cfg RetryConfig) {
	if c.log == nil {
		return
	}
	c.log.Warn("order gateway retry",
		slog.String("method", method),
		slog.Int("attempt", attempt),
		slog.Int("max_attempts", cfg.MaxAttempts),
		slog.Duration("backoff", backoffDelay(cfg.BaseDelay, cfg.MaxDelay, attempt)),
		slog.String("error", err.Error()),
	)
}

func (c *Client) incRetryMetric(method string) {
	if c.retriesCounter == nil {
		return
	}
	c.retriesCounter.WithLabelValues(method).Inc()
}

func normalizeRetry(cfg RetryConfig) RetryConfig {
	if cfg.MaxAttempts <= 0 {
		cfg.MaxAttempts = 3
	}
	if cfg.BaseDelay <= 0 {
		cfg.BaseDelay = 150 * time.Millisecond
	}
	if cfg.MaxDelay <= 0 {
		cfg.MaxDelay = 800 * time.Millisecond
	}
	if cfg.MaxDelay < cfg.BaseDelay {
		cfg.MaxDelay = cfg.BaseDelay
	}
	return cfg
}

func isRetryable(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, context.Canceled) {
		return false
	}
	if st, ok := status.FromError(err); ok {
		switch st.Code() {
		case codes.ResourceExhausted, codes.Unavailable, codes.DeadlineExceeded:
			return true
		default:
			return false
		}
	}
	var netErr net.Error
	if errors.As(err, &netErr) {
		return netErr.Timeout()
	}
	return false
}

func backoffDelay(base, max time.Duration, attempt int) time.Duration {
	if attempt <= 0 || base <= 0 {
		return 0
	}
	delay := base
	for i := 1; i < attempt; i++ {
		next := delay * 2
		if next < delay {
			delay = max
			break
		}
		delay = next
		if max > 0 && delay > max {
			return max
		}
	}
	if max > 0 && delay > max {
		return max
	}
	return delay
}

func wait(ctx context.Context, d time.Duration) error {
	if d <= 0 {
		return nil
	}
	if ctx == nil {
		time.Sleep(d)
		return nil
	}
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

var (
	gatewayRetriesTotal = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "gateway_retries_total",
			Help: "Total number of gateway retries.",
		},
		[]string{"method"},
	)
	registerGatewayMetricsOnce sync.Once
)

func registerMetrics() {
	registerGatewayMetricsOnce.Do(func() {
		prometheus.MustRegister(gatewayRetriesTotal)
	})
}
