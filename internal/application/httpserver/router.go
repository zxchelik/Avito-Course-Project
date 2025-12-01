package httpserver

import (
	"github.com/Avito-courses/course-go-avito-zxchelik.git/internal/handler"
	"github.com/Avito-courses/course-go-avito-zxchelik.git/internal/handler/status"
	"github.com/Avito-courses/course-go-avito-zxchelik.git/internal/repository"
	"github.com/Avito-courses/course-go-avito-zxchelik.git/internal/service"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/jackc/pgx/v5/pgxpool"
)

func SetupRouter(pool *pgxpool.Pool) *chi.Mux {
	r := chi.NewRouter()
	r.Use(middleware.Logger)

	r.Head("/healthcheck", statusHandler.HealthCheck)
	r.Get("/ping", statusHandler.Ping)

	courierController := handler.NewCourierController(
		service.NewCourierService(
			repository.NewCourierRepository(pool),
		),
	)
	courierController.RegisterRoutes(r)

	return r
}
