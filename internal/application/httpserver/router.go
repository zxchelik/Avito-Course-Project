package httpserver

import (
	courierhandler "github.com/Avito-courses/course-go-avito-zxchelik.git/internal/handler/courier"
	"github.com/Avito-courses/course-go-avito-zxchelik.git/internal/handler/status"
	courierrepo "github.com/Avito-courses/course-go-avito-zxchelik.git/internal/repository/courier"
	courierservice "github.com/Avito-courses/course-go-avito-zxchelik.git/internal/service/courier"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/jackc/pgx/v5/pgxpool"
)

func SetupRouter(pool *pgxpool.Pool) *chi.Mux {
	r := chi.NewRouter()
	r.Use(middleware.Logger)

	r.Head("/healthcheck", statusHandler.HealthCheck)
	r.Get("/ping", statusHandler.Ping)

	courierController := courierhandler.NewCourierController(
		courierservice.NewCourierService(
			courierrepo.NewCourierRepository(pool),
		),
	)
	courierController.RegisterRoutes(r)

	return r
}
