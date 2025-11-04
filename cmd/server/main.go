package main

import (
	"context"
	"errors"
	"fmt"
	"github.com/Avito-courses/course-go-avito-zxchelik.git/internal/config"
	server "github.com/Avito-courses/course-go-avito-zxchelik.git/internal/infrastructure/http"
	"github.com/Avito-courses/course-go-avito-zxchelik.git/internal/interfaces/healthcheck"
	"github.com/Avito-courses/course-go-avito-zxchelik.git/internal/interfaces/ping"
	"github.com/Avito-courses/course-go-avito-zxchelik.git/pkg/logger"
	"github.com/go-chi/chi"
	"log/slog"
	"net/http"
	"os/signal"
	"syscall"
	"time"
)

const (
	envLocal = "local"
	envProd  = "prod"
	envDev   = "dev"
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

	r := chi.NewRouter()
	// Создание роутеров
	pingHandler := ping.NewHandler()
	healthHandler := healthcheck.NewHandler()

	// Регистрация роутеров
	pingHandler.RegisterRoutes(r)
	healthHandler.RegisterRoutes(r)

	httpServer := server.NewServer(r, cfg)

	// Контекст завершится при получении SIGINT или SIGTERM
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	// Запускаем сервер в горутине
	errCh := make(chan error, 1)
	go func() {
		log.Info("starting server", slog.String("env", cfg.Env), slog.String("address", cfg.Address()))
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
