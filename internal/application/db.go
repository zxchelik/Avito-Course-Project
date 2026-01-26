package application

import (
	"context"
	"log/slog"

	"github.com/jackc/pgx/v5/pgxpool"
)

type DB struct {
	Pool *pgxpool.Pool
}

func NewDB(ctx context.Context, cfg *Postgres, log *slog.Logger) (*DB, error) {
	config, err := pgxpool.ParseConfig(cfg.DSN())
	if err != nil {
		log.Error("failed to create pgxpool", slog.String("error", err.Error()))
		return nil, err
	}
	config.MaxConns = cfg.MaxConns
	config.MinConns = cfg.MinConns
	config.MaxConnLifetime = cfg.MaxConnLifetime
	config.MaxConnIdleTime = cfg.MaxConnIdleTime
	config.HealthCheckPeriod = cfg.HealthCheckPeriod

	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		log.Error("failed to create pgxpool", slog.String("error", err.Error()))
		return nil, err
	}
	err = pool.Ping(ctx)
	if err != nil {
		log.Error("failed to ping pgxpool", slog.String("error", err.Error()))
	}

	log.Info("pgxpool created")
	return &DB{Pool: pool}, nil
}

func (d *DB) Close(log slog.Logger) {
	log.Info("closing pgxpool")
	d.Pool.Close()
}
