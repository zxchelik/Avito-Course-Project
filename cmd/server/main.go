package main

import (
	"context"
	"errors"
	"fmt"
	"github.com/Avito-courses/course-go-avito-zxchelik.git/internal/config"
	"github.com/Avito-courses/course-go-avito-zxchelik.git/internal/handler"
	"github.com/Avito-courses/course-go-avito-zxchelik.git/internal/httpserver"
	"github.com/Avito-courses/course-go-avito-zxchelik.git/pkg/logger"
	"github.com/jackc/pgx/v5/pgxpool"
	"log/slog"
	"net/http"
	"os/signal"
	"syscall"
	"time"
)

type User struct {
	id int
}

func (u User) ID() {
	fmt.Println(u.id)
}

func main() {
	cfg := config.MustLoad()

	log := logger.New(cfg.Env)

	pool, err := pgxpool.New(context.Background(), cfg.DSN())
	if err != nil {
		log.Error("failed to create pgxpool", slog.String("error", err.Error()))
		return
	}
	// Закрываем пул при завершении
	defer func() {
		log.Info("closing pgxpool")
		pool.Close()
	}()

	r := handler.NewHandlers(pool)

	httpServer := httpserver.NewServer(r, cfg)

	// Контекст завершится при получении SIGINT или SIGTERM
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	// Запускаем сервер в горутине
	errCh := make(chan error, 1)
	go func() {
		log.Info("starting server", slog.String("env", string(cfg.Env)), slog.String("address", cfg.Address()))
		if err := httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
		close(errCh)
	}()

	// Ждём сигнала или ошибки сервера
	select {
	case <-ctx.Done():
		log.Info("shutdown signal received", slog.String("signal", "SIGINT/SIGTERM"))
	case err := <-errCh:
		if err != nil {
			log.Error("server error", slog.String("error", err.Error()))
		}
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.ShutdownTimeout)
	defer cancel()

	log.Info("shutting down server", slog.Int64("graceful_timeout_seconds", int64(cfg.ShutdownTimeout/time.Second)))
	if err := httpServer.Shutdown(shutdownCtx); err != nil {
		log.Error("graceful shutdown failed", slog.String("error", err.Error()))
	} else {
		log.Info("server stopped gracefully")
	}
}
