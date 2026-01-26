package main

import (
	"context"
	"os/signal"
	"syscall"

	"github.com/Avito-courses/course-go-avito-zxchelik.git/internal/application/httpserver"
)

func main() {
	server, err := httpserver.NewServer()
	if err != nil {
		return
	}
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	if err := server.Run(ctx); err != nil {
		return
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), server.Cfg.Server.ShutdownTimeout)
	defer cancel()
	server.Shutdown(shutdownCtx)
}
