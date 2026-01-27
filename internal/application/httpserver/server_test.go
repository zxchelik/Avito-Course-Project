//go:build integration
// +build integration

package httpserver

import (
	"context"
	"flag"
	"io"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/Avito-courses/course-go-avito-zxchelik.git/internal/application"
	deliverymodel "github.com/Avito-courses/course-go-avito-zxchelik.git/internal/model"
	"github.com/Avito-courses/course-go-avito-zxchelik.git/internal/service/delivery"
	deliverypgx "github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
)

func startPostgres(t *testing.T) (testcontainers.Container, *pgxpool.Pool, string, string) {
	t.Helper()
	ctx := context.Background()
	req := testcontainers.ContainerRequest{
		Image:        "postgres:15-alpine",
		Env:          map[string]string{"POSTGRES_USER": "user", "POSTGRES_PASSWORD": "password", "POSTGRES_DB": "testdb"},
		ExposedPorts: []string{"5432/tcp"},
		WaitingFor:   wait.ForListeningPort("5432/tcp"),
	}

	container, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
		ContainerRequest: req,
		Started:          true,
	})
	if err != nil {
		t.Fatalf("start container: %v", err)
	}

	host, _ := container.Host(ctx)
	port, _ := container.MappedPort(ctx, "5432")
	dsn := "postgres://user:password@" + host + ":" + port.Port() + "/testdb?sslmode=disable"
	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		t.Fatalf("parse config: %v", err)
	}
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatalf("create pool: %v", err)
	}
	waitForPostgres(t, ctx, pool)

	return container, pool, host, port.Port()
}

func waitForPostgres(t *testing.T, ctx context.Context, pool *pgxpool.Pool) {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for {
		if err := pool.Ping(ctx); err == nil {
			return
		} else if time.Now().After(deadline) {
			t.Fatalf("postgres not ready after 10s: %v", err)
		}
		time.Sleep(100 * time.Millisecond)
	}
}

func writeConfig(t *testing.T, host, port, path string) {
	t.Helper()
	content := `
env: local
postgres:
  host: ` + host + `
  port: ` + port + `
  user: user
  password: password
  database: testdb
  maxConns: 5
  minConns: 1
  maxConnLifetime: 5m
  maxConnIdleTime: 5m
  healthCheckPeriod: 1m
server:
  host: 127.0.0.1
  port: 8080
  timeout: 1s
  idle_timeout: 1s
  shutdown_timeout: 1s
  delivery_check_interval: 1s
kafka:
  enabled: false
`
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("write config: %v", err)
	}
}

func TestNewServerAndShutdown(t *testing.T) {
	t.Parallel()

	container, pool, host, port := startPostgres(t)
	defer func() {
		pool.Close()
		_ = container.Terminate(context.Background())
	}()

	dir := t.TempDir()
	configPath := filepath.Join(dir, "cfg.yaml")
	writeConfig(t, host, port, configPath)

	// Avoid polluting global flags in tests.
	origArgs := os.Args
	defer func() { os.Args = origArgs }()
	os.Args = []string{"test-binary"}

	origCmd := flag.CommandLine
	flag.CommandLine = flag.NewFlagSet("test", flag.ExitOnError)
	defer func() { flag.CommandLine = origCmd }()

	_ = os.Setenv("CONFIG_PATH", configPath)
	defer func() { _ = os.Unsetenv("CONFIG_PATH") }()
	_ = os.Setenv("KAFKA_ENABLED", "false")
	defer func() { _ = os.Unsetenv("KAFKA_ENABLED") }()

	srv, err := NewServer()
	if err != nil {
		t.Fatalf("NewServer returned error: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	srv.Shutdown(ctx)
}

type stubCourierRepo struct{}

func (s *stubCourierRepo) GetAvailableForUpdate(context.Context, deliverypgx.Tx) (*deliverymodel.Courier, error) {
	return nil, deliverymodel.ErrNoAvailableCourier
}
func (s *stubCourierRepo) UpdateStatus(context.Context, deliverypgx.Tx, int, deliverymodel.CourierStatus) error {
	return nil
}
func (s *stubCourierRepo) ReleaseOverdueCouriers(context.Context, time.Time) (int64, error) {
	return 0, nil
}

func TestServerRunReturnsError(t *testing.T) {
	t.Parallel()
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	svc := delivery.NewService(nil, &stubCourierRepo{}, nil, nil, log)
	srv := &Server{
		Http: &http.Server{
			Addr:    "127.0.0.1:-1", // invalid port to trigger error quickly
			Handler: http.NewServeMux(),
		},
		Log:             log,
		Cfg:             &application.Config{Env: "local", Server: application.Server{DeliveryCheck: 10 * time.Millisecond}},
		DeliveryService: svc,
	}

	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()

	if err := srv.Run(ctx); err == nil {
		t.Fatalf("expected Run to return error on invalid listen addr")
	}
}
