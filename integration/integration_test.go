//go:build integration
// +build integration

package integration

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/Avito-courses/course-go-avito-zxchelik.git/internal/model"
	courierrepo "github.com/Avito-courses/course-go-avito-zxchelik.git/internal/repository/courier"
	deliveryrepo "github.com/Avito-courses/course-go-avito-zxchelik.git/internal/repository/delivery"
	courierservice "github.com/Avito-courses/course-go-avito-zxchelik.git/internal/service/courier"
	deliveryservice "github.com/Avito-courses/course-go-avito-zxchelik.git/internal/service/delivery"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
)

const (
	postgresUser     = "user"
	postgresPassword = "password"
	postgresDB       = "courier_db"
)

func startPostgres(t *testing.T) (testcontainers.Container, *pgxpool.Pool) {
	t.Helper()

	ctx := context.Background()
	req := testcontainers.ContainerRequest{
		Image:        "postgres:15-alpine",
		ExposedPorts: []string{"5432/tcp"},
		Env: map[string]string{
			"POSTGRES_USER":     postgresUser,
			"POSTGRES_PASSWORD": postgresPassword,
			"POSTGRES_DB":       postgresDB,
		},
		WaitingFor: wait.ForListeningPort("5432/tcp").WithStartupTimeout(2 * time.Minute),
	}

	container, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
		ContainerRequest: req,
		Started:          true,
	})
	if err != nil {
		t.Fatalf("failed to start postgres container: %v", err)
	}

	host, err := container.Host(ctx)
	if err != nil {
		_ = container.Terminate(ctx)
		t.Fatalf("failed to get container host: %v", err)
	}
	port, err := container.MappedPort(ctx, "5432")
	if err != nil {
		_ = container.Terminate(ctx)
		t.Fatalf("failed to get container port: %v", err)
	}

	dsn := fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=disable", postgresUser, postgresPassword, host, port.Port(), postgresDB)
	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		_ = container.Terminate(ctx)
		t.Fatalf("failed to parse config: %v", err)
	}

	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		_ = container.Terminate(ctx)
		t.Fatalf("failed to create pool: %v", err)
	}

	waitForPostgres(t, ctx, pool)
	applyMigrations(t, ctx, pool)

	t.Cleanup(func() {
		pool.Close()
		_ = container.Terminate(ctx)
	})

	return container, pool
}

func waitForPostgres(t *testing.T, ctx context.Context, pool *pgxpool.Pool) {
	t.Helper()

	deadline := time.Now().Add(15 * time.Second)
	for {
		if err := pool.Ping(ctx); err == nil {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("postgres not ready before deadline")
		}
		time.Sleep(250 * time.Millisecond)
	}
}

func applyMigrations(t *testing.T, ctx context.Context, pool *pgxpool.Pool) {
	t.Helper()

	stmt1 := `
CREATE TABLE IF NOT EXISTS couriers (
    id          BIGSERIAL PRIMARY KEY,
    name        TEXT NOT NULL,
    phone       TEXT NOT NULL UNIQUE,
    status      TEXT NOT NULL,
    created_at  TIMESTAMP DEFAULT now(),
    updated_at  TIMESTAMP DEFAULT now()
);`

	stmt2 := `
CREATE TABLE IF NOT EXISTS delivery (
    id              BIGSERIAL PRIMARY KEY,
    courier_id      BIGINT NOT NULL,
    order_id        VARCHAR(255) NOT NULL,
    assigned_at     TIMESTAMP NOT NULL DEFAULT NOW(),
    deadline        TIMESTAMP NOT NULL
);

ALTER TABLE couriers
    ADD COLUMN IF NOT EXISTS transport_type TEXT NOT NULL DEFAULT 'on_foot';`

	if _, err := pool.Exec(ctx, stmt1); err != nil {
		t.Fatalf("failed to apply migration 1: %v", err)
	}
	if _, err := pool.Exec(ctx, stmt2); err != nil {
		t.Fatalf("failed to apply migration 2: %v", err)
	}
}

func TestCourierAndDeliveryIntegration(t *testing.T) {
	_, pool := startPostgres(t)
	ctx := context.Background()

	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	courierRepo := courierrepo.NewCourierRepository(pool)
	deliveryRepo := deliveryrepo.NewDeliveryRepository(pool)

	courierSvc := courierservice.NewCourierService(courierRepo)
	deliverySvc := deliveryservice.NewService(pool, courierRepo, deliveryRepo, deliveryservice.NewDeliveryTimeFactory(), logger)

	created, err := courierSvc.Create(ctx, model.CourierCreate{
		Name:          "Ivan",
		Phone:         "12345",
		TransportType: model.CourierTransportTypeScooter,
	})
	if err != nil {
		t.Fatalf("failed to create courier: %v", err)
	}

	fetched, err := courierSvc.Get(ctx, created.ID)
	if err != nil {
		t.Fatalf("failed to fetch courier: %v", err)
	}
	if fetched.Phone != created.Phone || fetched.TransportType != created.TransportType {
		t.Fatalf("fetched courier mismatch: %+v vs %+v", fetched, created)
	}

	assignResult, err := deliverySvc.Assign(ctx, "order-1")
	if err != nil {
		t.Fatalf("failed to assign order: %v", err)
	}
	if assignResult.CourierID != created.ID || assignResult.OrderID != "order-1" {
		t.Fatalf("unexpected assignment result: %+v", assignResult)
	}

	statusAfterAssign, err := courierSvc.Get(ctx, created.ID)
	if err != nil {
		t.Fatalf("failed to fetch courier after assign: %v", err)
	}
	if statusAfterAssign.Status != model.CourierStatusBusy {
		t.Fatalf("expected busy status, got %s", statusAfterAssign.Status)
	}

	unassignResult, err := deliverySvc.Unassign(ctx, "order-1")
	if err != nil {
		t.Fatalf("failed to unassign order: %v", err)
	}
	if unassignResult.OrderID != "order-1" || unassignResult.CourierID != created.ID {
		t.Fatalf("unexpected unassign result: %+v", unassignResult)
	}

	statusAfterUnassign, err := courierSvc.Get(ctx, created.ID)
	if err != nil {
		t.Fatalf("failed to fetch courier after unassign: %v", err)
	}
	if statusAfterUnassign.Status != model.CourierStatusAvailable {
		t.Fatalf("expected available status, got %s", statusAfterUnassign.Status)
	}

	var deliveryCount int
	if err := pool.QueryRow(ctx, "SELECT COUNT(*) FROM delivery").Scan(&deliveryCount); err != nil {
		t.Fatalf("failed to check delivery count: %v", err)
	}
	if deliveryCount != 0 {
		t.Fatalf("expected no delivery rows, got %d", deliveryCount)
	}
}
