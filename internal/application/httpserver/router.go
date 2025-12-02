package httpserver

import (
	courierhandler "github.com/Avito-courses/course-go-avito-zxchelik.git/internal/handler/courier"
	deliveryhandler "github.com/Avito-courses/course-go-avito-zxchelik.git/internal/handler/delivery"
	"github.com/Avito-courses/course-go-avito-zxchelik.git/internal/handler/status"
	courierservice "github.com/Avito-courses/course-go-avito-zxchelik.git/internal/service/courier"
	deliveryservice "github.com/Avito-courses/course-go-avito-zxchelik.git/internal/service/delivery"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func SetupRouter(courierService *courierservice.CourierService, deliveryService *deliveryservice.Service) *chi.Mux {
	r := chi.NewRouter()
	r.Use(middleware.Logger)

	r.Head("/healthcheck", statusHandler.HealthCheck)
	r.Get("/ping", statusHandler.Ping)

	courierController := courierhandler.NewCourierController(
		courierService,
	)
	courierController.RegisterRoutes(r)

	deliveryController := deliveryhandler.NewController(
		deliveryService,
	)
	deliveryController.RegisterRoutes(r)

	return r
}
