//go:build integration
// +build integration

package application

import (
	"context"
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
)

func startPostgresContainer(t *testing.T) (testcontainers.Container, string, string) {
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
		t.Fatalf("failed to start container: %v", err)
	}
	host, _ := container.Host(ctx)
	port, _ := container.MappedPort(ctx, "5432")
	return container, host, port.Port()
}

func TestNewDBAndClose(t *testing.T) {
	t.Parallel()
	container, host, port := startPostgresContainer(t)
	ctx := context.Background()

	cfg := &Postgres{
		Host:              host,
		Port:              port,
		Username:          "user",
		Password:          "password",
		Database:          "testdb",
		MaxConns:          2,
		MinConns:          1,
		MaxConnLifetime:   0,
		MaxConnIdleTime:   0,
		HealthCheckPeriod: time.Second,
	}

	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	db, err := NewDB(ctx, cfg, log)
	if err != nil {
		t.Fatalf("NewDB returned error: %v", err)
	}
	if db == nil || db.Pool == nil {
		t.Fatalf("expected db pool to be initialized")
	}

	db.Close(*log)

	_ = container.Terminate(ctx)
}
