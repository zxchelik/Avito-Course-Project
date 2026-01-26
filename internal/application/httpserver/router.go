package httpserver

import (
	courierhandler "github.com/Avito-courses/course-go-avito-zxchelik.git/internal/handler/courier"
	deliveryhandler "github.com/Avito-courses/course-go-avito-zxchelik.git/internal/handler/delivery"
	"github.com/Avito-courses/course-go-avito-zxchelik.git/internal/handler/status"
	courierservice "github.com/Avito-courses/course-go-avito-zxchelik.git/internal/service/courier"
	deliveryservice "github.com/Avito-courses/course-go-avito-zxchelik.git/internal/service/delivery"
	"github.com/Avito-courses/course-go-avito-zxchelik.git/pkg/httpmiddleware"
	"github.com/go-chi/chi/v5"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"log/slog"
	"net/http"
	"sync"
)

func SetupRouter(courierService *courierservice.CourierService, deliveryService *deliveryservice.Service, log *slog.Logger) *chi.Mux {
	r := chi.NewRouter()
	registerMetrics()
	r.Use(httpmiddleware.RequestLogger(log))
	r.Use(httpmiddleware.Metrics(httpRequestsTotal, httpRequestDuration))

	r.Head("/healthcheck", statusHandler.HealthCheck)
	r.Get("/ping", statusHandler.Ping)
	r.Handle("/metrics", promhttp.Handler())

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

var (
	httpRequestsTotal = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "http_requests_total",
			Help: "Total number of HTTP requests",
		},
		[]string{"method", "path", "status"},
	)
	httpRequestDuration = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "http_request_duration_seconds",
			Help:    "Duration of HTTP requests.",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"method", "path", "status"},
	)
	registerMetricsOnce sync.Once
)

func registerMetrics() {
	registerMetricsOnce.Do(func() {
		prometheus.MustRegister(httpRequestsTotal, httpRequestDuration)
	})
}
