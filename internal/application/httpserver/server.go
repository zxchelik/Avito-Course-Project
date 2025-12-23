package httpserver

import (
	"context"
	"errors"
	"github.com/Avito-courses/course-go-avito-zxchelik.git/internal/application"
	ordergateway "github.com/Avito-courses/course-go-avito-zxchelik.git/internal/gateway/order"
	courierrepo "github.com/Avito-courses/course-go-avito-zxchelik.git/internal/repository/courier"
	deliveryrepo "github.com/Avito-courses/course-go-avito-zxchelik.git/internal/repository/delivery"
	courierservice "github.com/Avito-courses/course-go-avito-zxchelik.git/internal/service/courier"
	deliveryservice "github.com/Avito-courses/course-go-avito-zxchelik.git/internal/service/delivery"
	orderassigner "github.com/Avito-courses/course-go-avito-zxchelik.git/internal/worker/order_assigner"
	"github.com/Avito-courses/course-go-avito-zxchelik.git/pkg/logger"
	"log/slog"
	"net/http"
	"time"
)

type Server struct {
	Http            *http.Server
	Log             *slog.Logger
	Cfg             *application.Config
	DeliveryService *deliveryservice.Service
	OrderGateway    ordergateway.Gateway
	OrderWorker     *orderassigner.Worker
}

func NewServer() (*Server, error) {
	cfg := application.MustLoad()

	log := logger.New(cfg.Env)

	db, err := application.NewDB(context.Background(), &cfg.Postgres, log)
	if err != nil {
		return nil, err
	}

	courierRepo := courierrepo.NewCourierRepository(db.Pool)
	deliveryRepo := deliveryrepo.NewDeliveryRepository(db.Pool)

	courierService := courierservice.NewCourierService(courierRepo)
	deliveryService := deliveryservice.NewService(db.Pool, courierRepo, deliveryRepo, deliveryservice.NewDeliveryTimeFactory(), log)

	router := SetupRouter(courierService, deliveryService)

	gatewayCtx, cancel := context.WithTimeout(context.Background(), cfg.Timeout)
	defer cancel()
	orderGateway, err := ordergateway.NewClient(gatewayCtx, cfg.OrderGateway.GRPCAddress, log)
	if err != nil {
		return nil, err
	}
	orderWorker := orderassigner.New(orderGateway, deliveryService, log, 5*time.Second)

	return &Server{
		Http: &http.Server{
			Addr:         cfg.Server.Address(),
			Handler:      router,
			ReadTimeout:  cfg.Timeout,
			WriteTimeout: cfg.Timeout,
			IdleTimeout:  cfg.IdleTimeout,
		},
		Log:             log,
		Cfg:             cfg,
		DeliveryService: deliveryService,
		OrderGateway:    orderGateway,
		OrderWorker:     orderWorker,
	}, nil
}

func (s *Server) Run(ctx context.Context) error {
	errCh := make(chan error, 1)
	go s.DeliveryService.StartOverdueWatcher(ctx, s.Cfg.Server.DeliveryCheck)
	go s.OrderWorker.Start(ctx)
	go func() {
		s.Log.Info("starting server", slog.String("env", string(s.Cfg.Env)), slog.String("address", s.Cfg.Address()))
		if err := s.Http.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
		close(errCh)
	}()

	select {
	case <-ctx.Done():
		s.Log.Info("shutdown signal received", slog.String("signal", "SIGINT/SIGTERM"))
		return nil
	case err := <-errCh:
		if err != nil {
			s.Log.Error("server error", slog.String("error", err.Error()))
			return err
		}
		return nil
	}
}

func (s *Server) Shutdown(ctx context.Context) {
	s.Log.Info("shutting down server", slog.Int64("graceful_timeout_seconds", int64(s.Cfg.ShutdownTimeout/time.Second)))
	if err := s.Http.Shutdown(ctx); err != nil {
		s.Log.Error("graceful shutdown failed", slog.String("error", err.Error()))
	} else {
		s.Log.Info("server stopped gracefully")
	}
	if err := s.OrderGateway.Close(); err != nil {
		s.Log.Error("order gateway close failed", slog.String("error", err.Error()))
	}
}
