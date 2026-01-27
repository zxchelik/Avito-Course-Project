//go:build integration
// +build integration

package courier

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
		t.Fatalf("apply migration couriers: %v", err)
	}
	if _, err := pool.Exec(ctx, stmt2); err != nil {
		t.Fatalf("apply migration delivery: %v", err)
	}
}

func TestCourierRepository_CRUD(t *testing.T) {
	t.Parallel()
	pg := startPostgres(t)
	repo := NewCourierRepository(pg.pool)
	ctx := context.Background()

	created, err := repo.Create(ctx, &model.Courier{
		Name:          "Ivan",
		Phone:         "12345",
		TransportType: model.CourierTransportTypeCar,
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if created.ID == 0 {
		t.Fatalf("expected id assigned")
	}

	fetched, err := repo.Get(ctx, created.ID)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if fetched.Phone != "12345" || fetched.TransportType != model.CourierTransportTypeCar {
		t.Fatalf("unexpected fetched courier: %+v", fetched)
	}

	all, err := repo.GetAll(ctx)
	if err != nil {
		t.Fatalf("get all: %v", err)
	}
	if len(all) != 1 {
		t.Fatalf("expected 1 courier, got %d", len(all))
	}

	updated, err := repo.Update(ctx, &model.Courier{
		ID:            created.ID,
		Name:          "Ivan Updated",
		Phone:         "67890",
		Status:        model.CourierStatusPaused,
		TransportType: model.CourierTransportTypeScooter,
	})
	if err != nil {
		t.Fatalf("update: %v", err)
	}
	if updated.Name != "Ivan Updated" || updated.Status != model.CourierStatusPaused || updated.TransportType != model.CourierTransportTypeScooter {
		t.Fatalf("unexpected updated courier: %+v", updated)
	}

	tx, err := pg.pool.Begin(ctx)
	if err != nil {
		t.Fatalf("begin tx: %v", err)
	}

	if err := repo.UpdateStatus(ctx, tx, created.ID, model.CourierStatusBusy); err != nil {
		t.Fatalf("update status: %v", err)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatalf("commit tx: %v", err)
	}
	statusAfter, err := repo.Get(ctx, created.ID)
	if err != nil {
		t.Fatalf("get after status: %v", err)
	}
	if statusAfter.Status != model.CourierStatusBusy {
		t.Fatalf("expected status busy, got %s", statusAfter.Status)
	}
}

func TestCourierRepository_GetAvailableAndRelease(t *testing.T) {
	t.Parallel()
	pg := startPostgres(t)
	repo := NewCourierRepository(pg.pool)
	ctx := context.Background()

	c1, _ := repo.Create(ctx, &model.Courier{
		Name:          "First",
		Phone:         "111",
		TransportType: model.CourierTransportTypeOnFoot,
	})
	c2, _ := repo.Create(ctx, &model.Courier{
		Name:          "Second",
		Phone:         "222",
		TransportType: model.CourierTransportTypeOnFoot,
	})
	tx, err := pg.pool.Begin(ctx)
	if err != nil {
		t.Fatalf("begin tx: %v", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	available, err := repo.GetAvailableForUpdate(ctx, tx)
	if err != nil {
		t.Fatalf("available: %v", err)
	}
	if available.ID != c1.ID {
		t.Fatalf("expected first courier, got %d", available.ID)
	}
	if err := tx.Rollback(ctx); err != nil {
		t.Fatalf("rollback: %v", err)
	}

	_, err = pg.pool.Exec(ctx, "UPDATE couriers SET status=$1 WHERE id=$2", model.CourierStatusBusy, c2.ID)
	if err != nil {
		t.Fatalf("set busy: %v", err)
	}

	_, err = pg.pool.Exec(ctx, "INSERT INTO delivery (courier_id, order_id, deadline) VALUES ($1, $2, $3)", c2.ID, "order-1", time.Now().Add(-time.Minute))
	if err != nil {
		t.Fatalf("insert delivery: %v", err)
	}
	// release busy couriers with overdue deliveries
	affected, err := repo.ReleaseOverdueCouriers(ctx, time.Now())
	if err != nil {
		t.Fatalf("release overdue: %v", err)
	}
	if affected == 0 {
		t.Fatalf("expected overdue couriers to be released")
	}
}

func TestCourierRepository_ErrorCases(t *testing.T) {
	t.Parallel()
	pg := startPostgres(t)
	repo := NewCourierRepository(pg.pool)
	ctx := context.Background()

	first, _ := repo.Create(ctx, &model.Courier{
		Name:          "Dup",
		Phone:         "999",
		TransportType: model.CourierTransportTypeCar,
	})
	other, _ := repo.Create(ctx, &model.Courier{
		Name:          "Dup2",
		Phone:         "888",
		TransportType: model.CourierTransportTypeCar,
	})
	_, err := repo.Update(ctx, &model.Courier{
		ID:            other.ID,
		Name:          "changed",
		Phone:         first.Phone,
		Status:        model.CourierStatusAvailable,
		TransportType: model.CourierTransportTypeOnFoot,
	})
	if err == nil || !errors.Is(err, model.ErrPhoneExists) {
		t.Fatalf("expected ErrPhoneExists on update, got %v", err)
	}

	_, err = repo.Create(ctx, &model.Courier{
		Name:          "Dup3",
		Phone:         "999",
		TransportType: model.CourierTransportTypeCar,
	})
	if err == nil || !errors.Is(err, model.ErrPhoneExists) {
		t.Fatalf("expected ErrPhoneExists, got %v", err)
	}

	_, err = repo.Get(ctx, 999)
	if !errors.Is(err, model.ErrCourierNotFound) {
		t.Fatalf("expected ErrCourierNotFound, got %v", err)
	}

	tx, _ := pg.pool.Begin(ctx)
	defer func() { _ = tx.Rollback(ctx) }()
	err = repo.UpdateStatus(ctx, tx, 999, model.CourierStatusBusy)
	if !errors.Is(err, model.ErrCourierNotFound) {
		t.Fatalf("expected ErrCourierNotFound for update status, got %v", err)
	}

	_, _ = pg.pool.Exec(ctx, "UPDATE couriers SET status=$1", model.CourierStatusBusy)

	_, err = repo.GetAvailableForUpdate(ctx, tx)
	if !errors.Is(err, model.ErrNoAvailableCourier) {
		t.Fatalf("expected ErrNoAvailableCourier, got %v", err)
	}
}
