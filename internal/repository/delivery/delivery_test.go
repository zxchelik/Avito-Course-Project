//go:build integration
// +build integration

package delivery

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/Avito-courses/course-go-avito-zxchelik.git/internal/model"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
)

type pgContainer struct {
	container testcontainers.Container
	pool      *pgxpool.Pool
}

func startPostgres(t *testing.T) *pgContainer {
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
	dsn := fmt.Sprintf("postgres://user:password@%s:%s/testdb?sslmode=disable", host, port.Port())
	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		t.Fatalf("parse config: %v", err)
	}
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatalf("create pool: %v", err)
	}

	waitForPostgres(t, ctx, pool)
	applyMigrations(t, ctx, pool)

	t.Cleanup(func() {
		pool.Close()
		_ = container.Terminate(ctx)
	})

	return &pgContainer{container: container, pool: pool}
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

func applyMigrations(t *testing.T, ctx context.Context, pool *pgxpool.Pool) {
	t.Helper()
	stmt1 := `
CREATE TABLE IF NOT EXISTS couriers (
    id          BIGSERIAL PRIMARY KEY,
    name        TEXT NOT NULL,
    phone       TEXT NOT NULL UNIQUE,
    status      TEXT NOT NULL,
    created_at  TIMESTAMP DEFAULT now(),
    updated_at  TIMESTAMP DEFAULT now(),
    transport_type TEXT NOT NULL DEFAULT 'on_foot'
);`

	stmt2 := `
CREATE TABLE IF NOT EXISTS delivery (
    id              BIGSERIAL PRIMARY KEY,
    courier_id      BIGINT NOT NULL,
    order_id        VARCHAR(255) NOT NULL,
    assigned_at     TIMESTAMP NOT NULL DEFAULT NOW(),
    deadline        TIMESTAMP NOT NULL
);`

	if _, err := pool.Exec(ctx, stmt1); err != nil {
		t.Fatalf("apply migration couriers: %v", err)
	}
	if _, err := pool.Exec(ctx, stmt2); err != nil {
		t.Fatalf("apply migration delivery: %v", err)
	}
}

func seedCourier(t *testing.T, pool *pgxpool.Pool) int {
	t.Helper()
	var id int
	err := pool.QueryRow(context.Background(),
		"INSERT INTO couriers (name, phone, status, transport_type) VALUES ($1, $2, $3, $4) RETURNING id",
		"courier", "555", model.CourierStatusAvailable, model.CourierTransportTypeOnFoot,
	).Scan(&id)
	if err != nil {
		t.Fatalf("seed courier: %v", err)
	}
	return id
}

func TestDeliveryRepository_CreateAndDelete(t *testing.T) {
	t.Parallel()
	pg := startPostgres(t)
	repo := NewDeliveryRepository(pg.pool)
	ctx := context.Background()
	courierID := seedCourier(t, pg.pool)

	tx, err := pg.pool.Begin(ctx)
	if err != nil {
		t.Fatalf("begin tx: %v", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	created, err := repo.Create(ctx, tx, &model.Delivery{
		CourierID: courierID,
		OrderID:   "order-123",
		Deadline:  time.Now().Add(time.Hour),
	})
	if err != nil {
		t.Fatalf("create delivery: %v", err)
	}
	if created.ID == 0 || created.CourierID != courierID || created.OrderID != "order-123" {
		t.Fatalf("unexpected created delivery: %+v", created)
	}

	deleted, err := repo.DeleteByOrderID(ctx, tx, "order-123")
	if err != nil {
		t.Fatalf("delete delivery: %v", err)
	}
	if deleted.ID != created.ID {
		t.Fatalf("expected deleted delivery id %d, got %d", created.ID, deleted.ID)
	}

	_, err = repo.DeleteByOrderID(ctx, tx, "missing")
	if !errors.Is(err, model.ErrDeliveryNotFound) {
		t.Fatalf("expected ErrDeliveryNotFound, got %v", err)
	}
}
