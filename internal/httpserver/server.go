package httpserver

import (
	"github.com/Avito-courses/course-go-avito-zxchelik.git/internal/config"
	"net/http"
)

func NewServer(router http.Handler, cfg *config.Config) *http.Server {
	return &http.Server{
		Addr:         cfg.Server.Address(),
		Handler:      router,
		ReadTimeout:  cfg.Timeout,
		WriteTimeout: cfg.Timeout,
		IdleTimeout:  cfg.IdleTimeout,
	}
}
