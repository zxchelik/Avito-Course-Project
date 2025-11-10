package handler

import (
	"github.com/Avito-courses/course-go-avito-zxchelik.git/internal/handler/status"
	"github.com/Avito-courses/course-go-avito-zxchelik.git/internal/repository"
	"github.com/Avito-courses/course-go-avito-zxchelik.git/internal/service"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/jackc/pgx/v5/pgxpool"
)

func NewHandlers(pool *pgxpool.Pool) *chi.Mux {
	r := chi.NewRouter()
	r.Use(middleware.Logger)

	r.Head("/healthcheck", statusHandler.HealthCheck)
	r.Get("/ping", statusHandler.Ping)

	courierRepository := repository.NewCourierRepository(pool)
	courierService := service.NewCourierService(courierRepository)
	courierController := NewCourierController(courierService)
	courierController.RegisterRoutes(r)

	return r
}
