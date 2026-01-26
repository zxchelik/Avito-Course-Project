package delivery

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/Avito-courses/course-go-avito-zxchelik.git/internal/model"
	"github.com/jackc/pgx/v5"
)

type Service struct {
	txManager    txManager
	courierRepo  courierRepository
	deliveryRepo deliveryRepository
	factory      deadlineFactory
	log          *slog.Logger
}

type AssignmentResult struct {
	CourierID        int                        `json:"courier_id"`
	OrderID          string                     `json:"order_id"`
	TransportType    model.CourierTransportType `json:"transport_type"`
	DeliveryDeadline time.Time                  `json:"delivery_deadline"`
}

type UnassignResult struct {
	OrderID   string `json:"order_id"`
	CourierID int    `json:"courier_id"`
}

type ReleaseResult struct {
	OrderID   string `json:"order_id"`
	CourierID int    `json:"courier_id"`
}

func NewService(
	pool txManager,
	courierRepo courierRepository,
	deliveryRepo deliveryRepository,
	factory deadlineFactory,
	log *slog.Logger,
) *Service {
	return &Service{
		txManager:    pool,
		courierRepo:  courierRepo,
		deliveryRepo: deliveryRepo,
		factory:      factory,
		log:          log,
	}
}

func (s *Service) Assign(ctx context.Context, orderID string) (*AssignmentResult, error) {
	if orderID == "" {
		return nil, ErrOrderIDRequired
	}

	tx, err := s.txManager.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	courier, err := s.courierRepo.GetAvailableForUpdate(ctx, tx)
	if err != nil {
		switch {
		case errors.Is(err, model.ErrNoAvailableCourier):
			return nil, ErrNoAvailableCourier
		default:
			return nil, err
		}
	}

	now := time.Now().UTC()
	deadline, err := s.factory.Deadline(courier.TransportType, now)
	if err != nil {
		return nil, err
	}

	_, err = s.deliveryRepo.Create(ctx, tx, &model.Delivery{
		CourierID: courier.ID,
		OrderID:   orderID,
		Deadline:  deadline,
	})
	if err != nil {
		return nil, err
	}

	if err = s.courierRepo.UpdateStatus(ctx, tx, courier.ID, model.CourierStatusBusy); err != nil {
		return nil, err
	}

	if err = tx.Commit(ctx); err != nil {
		return nil, err
	}

	return &AssignmentResult{
		CourierID:        courier.ID,
		OrderID:          orderID,
		TransportType:    courier.TransportType,
		DeliveryDeadline: deadline,
	}, nil
}

func (s *Service) Unassign(ctx context.Context, orderID string) (*UnassignResult, error) {
	if orderID == "" {
		return nil, ErrOrderIDRequired
	}

	tx, err := s.txManager.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	delivery, err := s.deliveryRepo.DeleteByOrderID(ctx, tx, orderID)
	if err != nil {
		switch {
		case errors.Is(err, model.ErrDeliveryNotFound):
			return nil, ErrDeliveryNotFound
		default:
			return nil, err
		}
	}

	if err = s.courierRepo.UpdateStatus(ctx, tx, delivery.CourierID, model.CourierStatusAvailable); err != nil {
		return nil, err
	}

	if err = tx.Commit(ctx); err != nil {
		return nil, err
	}

	return &UnassignResult{
		OrderID:   orderID,
		CourierID: delivery.CourierID,
	}, nil
}

func (s *Service) Release(ctx context.Context, orderID string) (*ReleaseResult, error) {
	if orderID == "" {
		return nil, ErrOrderIDRequired
	}

	tx, err := s.txManager.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	delivery, err := s.deliveryRepo.GetByOrderID(ctx, tx, orderID)
	if err != nil {
		switch {
		case errors.Is(err, model.ErrDeliveryNotFound):
			return nil, ErrDeliveryNotFound
		default:
			return nil, err
		}
	}

	if err = s.courierRepo.UpdateStatus(ctx, tx, delivery.CourierID, model.CourierStatusAvailable); err != nil {
		return nil, err
	}

	if err = tx.Commit(ctx); err != nil {
		return nil, err
	}

	return &ReleaseResult{
		OrderID:   orderID,
		CourierID: delivery.CourierID,
	}, nil
}

func (s *Service) StartOverdueWatcher(ctx context.Context, interval time.Duration) {
	if interval <= 0 {
		interval = 10 * time.Second
	}

	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case tickTime := <-ticker.C:
			if _, err := s.courierRepo.ReleaseOverdueCouriers(ctx, tickTime.UTC()); err != nil {
				if s.log != nil {
					s.log.Error("failed to release overdue couriers", slog.String("error", err.Error()))
				}
			}
		}
	}
}
