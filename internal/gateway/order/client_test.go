package order

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/testutil"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestClientCallWithRetry(t *testing.T) {
	counter := prometheus.NewCounterVec(
		prometheus.CounterOpts{Name: "gateway_retries_total", Help: "test"},
		[]string{"method"},
	)
	client := &Client{
		log: slog.New(slog.NewTextHandler(io.Discard, nil)),
		retry: RetryConfig{
			Enabled:     true,
			MaxAttempts: 3,
			BaseDelay:   time.Nanosecond,
			MaxDelay:    time.Nanosecond,
		},
		retriesCounter: counter,
	}

	var calls int
	err := client.callWithRetry(context.Background(), "GetOrderById", func(ctx context.Context) error {
		calls++
		if calls < 3 {
			return status.Error(codes.ResourceExhausted, "rate limited")
		}
		return nil
	})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if calls != 3 {
		t.Fatalf("expected 3 attempts, got %d", calls)
	}
	if got := testutil.ToFloat64(counter.WithLabelValues("GetOrderById")); got != 2 {
		t.Fatalf("expected 2 retries, got %v", got)
	}
}

func TestClientCallWithRetry_NoRetryOnPermanentError(t *testing.T) {
	counter := prometheus.NewCounterVec(
		prometheus.CounterOpts{Name: "gateway_retries_total", Help: "test"},
		[]string{"method"},
	)
	client := &Client{
		log: slog.New(slog.NewTextHandler(io.Discard, nil)),
		retry: RetryConfig{
			Enabled:     true,
			MaxAttempts: 5,
			BaseDelay:   time.Nanosecond,
			MaxDelay:    time.Nanosecond,
		},
		retriesCounter: counter,
	}

	var calls int
	err := client.callWithRetry(context.Background(), "GetOrders", func(ctx context.Context) error {
		calls++
		return errors.New("boom")
	})
	if err == nil {
		t.Fatal("expected error")
	}
	if calls != 1 {
		t.Fatalf("expected 1 attempt, got %d", calls)
	}
	if got := testutil.ToFloat64(counter.WithLabelValues("GetOrders")); got != 0 {
		t.Fatalf("expected 0 retries, got %v", got)
	}
}
