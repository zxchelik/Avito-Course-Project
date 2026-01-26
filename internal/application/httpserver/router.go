package httpserver

import (
	"log/slog"
	"sync"

	"github.com/Avito-courses/course-go-avito-zxchelik.git/internal/application"
	courierhandler "github.com/Avito-courses/course-go-avito-zxchelik.git/internal/handler/courier"
	deliveryhandler "github.com/Avito-courses/course-go-avito-zxchelik.git/internal/handler/delivery"
	status "github.com/Avito-courses/course-go-avito-zxchelik.git/internal/handler/status"
	courierservice "github.com/Avito-courses/course-go-avito-zxchelik.git/internal/service/courier"
	deliveryservice "github.com/Avito-courses/course-go-avito-zxchelik.git/internal/service/delivery"
	"github.com/Avito-courses/course-go-avito-zxchelik.git/pkg/httpmiddleware"
	"github.com/Avito-courses/course-go-avito-zxchelik.git/pkg/ratelimiter"
	"github.com/go-chi/chi/v5"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

func SetupRouter(courierService *courierservice.CourierService, deliveryService *deliveryservice.Service, log *slog.Logger, rateLimiter application.RateLimiter) *chi.Mux {
	r := chi.NewRouter()
	registerMetrics()
	r.Use(httpmiddleware.RequestLogger(log))
	r.Use(httpmiddleware.Metrics(httpRequestsTotal, httpRequestDuration))
	if rateLimiter.Enabled {
		limiter := ratelimiter.New(ratelimiter.Config{
			RPS:   rateLimiter.RPS,
			Burst: rateLimiter.Burst,
		})
		if limiter != nil {
			r.Use(httpmiddleware.RateLimit(limiter, log, rateLimiter.Mode, rateLimitExceededTotal))
		}
	}

	r.Head("/healthcheck", status.HealthCheck)
	r.Get("/ping", status.Ping)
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
	rateLimitExceededTotal = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "rate_limit_exceeded_total",
			Help: "Total number of requests rejected by rate limiter.",
		},
		[]string{"method", "path"},
	)
	registerMetricsOnce sync.Once
)

func registerMetrics() {
	registerMetricsOnce.Do(func() {
		prometheus.MustRegister(httpRequestsTotal, httpRequestDuration, rateLimitExceededTotal)
	})
}
