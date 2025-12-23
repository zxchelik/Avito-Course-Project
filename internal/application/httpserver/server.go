package httpserver

import (
	"context"
	"errors"
	"fmt"
	"github.com/Avito-courses/course-go-avito-zxchelik.git/internal/application"
	ordergateway "github.com/Avito-courses/course-go-avito-zxchelik.git/internal/gateway/order"
	orderstatus "github.com/Avito-courses/course-go-avito-zxchelik.git/internal/gateway/orderstatus"
	courierrepo "github.com/Avito-courses/course-go-avito-zxchelik.git/internal/repository/courier"
	deliveryrepo "github.com/Avito-courses/course-go-avito-zxchelik.git/internal/repository/delivery"
	courierservice "github.com/Avito-courses/course-go-avito-zxchelik.git/internal/service/courier"
	deliveryservice "github.com/Avito-courses/course-go-avito-zxchelik.git/internal/service/delivery"
	orderevents "github.com/Avito-courses/course-go-avito-zxchelik.git/internal/service/order_events"
	transportkafka "github.com/Avito-courses/course-go-avito-zxchelik.git/internal/transport/kafka"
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
	KafkaConsumer   *transportkafka.Consumer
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

	router := SetupRouter(courierService, deliveryService, log)

	gatewayCtx, cancel := context.WithTimeout(context.Background(), cfg.Timeout)
	defer cancel()
	grpcAddr := fmt.Sprintf("%s:%d", cfg.OrderGateway.Host, cfg.OrderGateway.GRPCPort)
	orderGateway, err := ordergateway.NewClient(gatewayCtx, grpcAddr, log)
	if err != nil {
		return nil, err
	}
	orderWorker := orderassigner.New(orderGateway, deliveryService, log, 5*time.Second)

	httpBaseURL := fmt.Sprintf("http://%s:%d", cfg.OrderGateway.Host, cfg.OrderGateway.HTTPPort)
	orderStatusGateway, err := orderstatus.NewClient(httpBaseURL, cfg.Timeout)
	if err != nil {
		return nil, err
	}

	orderEventProcessor := orderevents.NewProcessor(orderStatusGateway, deliveryService, log, cfg.OrderGateway.VerifyStatus)

	var kafkaConsumer *transportkafka.Consumer
	if cfg.Kafka.Enabled {
		kafkaConsumer, err = transportkafka.NewConsumer(transportkafka.Config{
			Brokers:       cfg.Kafka.Brokers,
			Topic:         cfg.Kafka.OrderTopic,
			ConsumerGroup: cfg.Kafka.ConsumerGroup,
		}, orderEventProcessor, log)
		if err != nil {
			return nil, err
		}
	}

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
		KafkaConsumer:   kafkaConsumer,
	}, nil
}

func (s *Server) Run(ctx context.Context) error {
	errCh := make(chan error, 1)
	go s.DeliveryService.StartOverdueWatcher(ctx, s.Cfg.Server.DeliveryCheck)
	if s.Cfg.Features.OrderPollingEnabled {
		go s.OrderWorker.Start(ctx)
	}
	if s.KafkaConsumer != nil {
		go func() {
			if err := s.KafkaConsumer.Run(ctx); err != nil && !errors.Is(err, context.Canceled) {
				s.Log.Error("kafka consumer stopped with error", slog.String("error", err.Error()))
			}
		}()
	}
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
	if s.KafkaConsumer != nil {
		if err := s.KafkaConsumer.Close(); err != nil {
			s.Log.Error("kafka consumer close failed", slog.String("error", err.Error()))
		}
	}
}
