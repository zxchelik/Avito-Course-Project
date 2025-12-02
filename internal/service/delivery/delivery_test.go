package delivery

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/Avito-courses/course-go-avito-zxchelik.git/internal/model"
	"github.com/golang/mock/gomock"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

type fakeTx struct {
	committed   bool
	rolledBack  bool
	commitErr   error
	rollbackErr error
}

type fakeBatchResults struct{}

func (f *fakeBatchResults) Exec() (pgconn.CommandTag, error) { return pgconn.CommandTag{}, nil }
func (f *fakeBatchResults) Query() (pgx.Rows, error)         { return nil, nil }
func (f *fakeBatchResults) QueryRow() pgx.Row                { return nil }
func (f *fakeBatchResults) Close() error                     { return nil }

var _ pgx.BatchResults = (*fakeBatchResults)(nil)

func (tx *fakeTx) Begin(ctx context.Context) (pgx.Tx, error) { return tx, nil }
func (tx *fakeTx) Commit(context.Context) error {
	tx.committed = true
	return tx.commitErr
}
func (tx *fakeTx) Rollback(context.Context) error {
	tx.rolledBack = true
	return tx.rollbackErr
}
func (tx *fakeTx) CopyFrom(context.Context, pgx.Identifier, []string, pgx.CopyFromSource) (int64, error) {
	return 0, nil
}
func (tx *fakeTx) SendBatch(context.Context, *pgx.Batch) pgx.BatchResults {
	return &fakeBatchResults{}
}
func (tx *fakeTx) LargeObjects() pgx.LargeObjects { return pgx.LargeObjects{} }
func (tx *fakeTx) Prepare(context.Context, string, string) (*pgconn.StatementDescription, error) {
	return nil, nil
}
func (tx *fakeTx) Exec(context.Context, string, ...any) (pgconn.CommandTag, error) {
	return pgconn.CommandTag{}, nil
}
func (tx *fakeTx) Query(context.Context, string, ...any) (pgx.Rows, error) { return nil, nil }
func (tx *fakeTx) QueryRow(context.Context, string, ...any) pgx.Row        { return nil }
func (tx *fakeTx) Conn() *pgx.Conn                                         { return nil }

var _ pgx.Tx = (*fakeTx)(nil)

func TestService_Assign(t *testing.T) {
	t.Parallel()

	t.Run("success", func(t *testing.T) {
		t.Parallel()
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		tx := &fakeTx{}

		txManager := NewMocktxManager(ctrl)
		txManager.EXPECT().BeginTx(gomock.Any(), gomock.Any()).Return(tx, nil)

		courierRepo := NewMockcourierRepository(ctrl)
		courierRepo.EXPECT().GetAvailableForUpdate(gomock.Any(), tx).
			Return(&model.Courier{ID: 1, TransportType: model.CourierTransportTypeCar}, nil)
		courierRepo.EXPECT().UpdateStatus(gomock.Any(), tx, 1, model.CourierStatusBusy).Return(nil)
		courierRepo.EXPECT().ReleaseOverdueCouriers(gomock.Any(), gomock.Any()).AnyTimes()

		deliveryRepo := NewMockdeliveryRepository(ctrl)
		deliveryRepo.EXPECT().Create(gomock.Any(), tx, gomock.Any()).
			DoAndReturn(func(_ context.Context, _ pgx.Tx, delivery *model.Delivery) (*model.Delivery, error) {
				if delivery.OrderID != "order-1" || delivery.CourierID != 1 {
					t.Fatalf("unexpected delivery: %+v", delivery)
				}
				return delivery, nil
			})

		factory := NewMockdeadlineFactory(ctrl)
		factory.EXPECT().Deadline(model.CourierTransportTypeCar, gomock.Any()).
			DoAndReturn(func(_ model.CourierTransportType, now time.Time) (time.Time, error) {
				return now.Add(time.Minute), nil
			})

		service := NewService(txManager, courierRepo, deliveryRepo, factory, nil)

		result, err := service.Assign(context.Background(), "order-1")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if result.CourierID != 1 || result.OrderID != "order-1" || result.TransportType != model.CourierTransportTypeCar {
			t.Fatalf("unexpected result: %+v", result)
		}
		if !tx.committed {
			t.Fatalf("expected commit")
		}
		if !tx.rolledBack {
			t.Fatalf("expected rollback to be called via defer")
		}
	})

	t.Run("order_id_required", func(t *testing.T) {
		t.Parallel()
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()
		service := NewService(NewMocktxManager(ctrl), NewMockcourierRepository(ctrl), NewMockdeliveryRepository(ctrl), NewMockdeadlineFactory(ctrl), nil)
		if _, err := service.Assign(context.Background(), ""); !errors.Is(err, ErrOrderIDRequired) {
			t.Fatalf("expected ErrOrderIDRequired, got %v", err)
		}
	})

	t.Run("begin_tx_error", func(t *testing.T) {
		t.Parallel()
		expectedErr := errors.New("begin failed")
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		txManager := NewMocktxManager(ctrl)
		txManager.EXPECT().BeginTx(gomock.Any(), gomock.Any()).Return(nil, expectedErr)

		service := NewService(txManager, NewMockcourierRepository(ctrl), NewMockdeliveryRepository(ctrl), NewMockdeadlineFactory(ctrl), nil)
		if _, err := service.Assign(context.Background(), "order"); !errors.Is(err, expectedErr) {
			t.Fatalf("expected %v, got %v", expectedErr, err)
		}
	})

	t.Run("no_available_courier", func(t *testing.T) {
		t.Parallel()
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()
		tx := &fakeTx{}
		txManager := NewMocktxManager(ctrl)
		txManager.EXPECT().BeginTx(gomock.Any(), gomock.Any()).Return(tx, nil)

		courierRepo := NewMockcourierRepository(ctrl)
		courierRepo.EXPECT().GetAvailableForUpdate(gomock.Any(), tx).Return(nil, model.ErrNoAvailableCourier)
		courierRepo.EXPECT().ReleaseOverdueCouriers(gomock.Any(), gomock.Any()).AnyTimes()

		service := NewService(txManager, courierRepo, NewMockdeliveryRepository(ctrl), NewMockdeadlineFactory(ctrl), nil)
		if _, err := service.Assign(context.Background(), "order"); !errors.Is(err, ErrNoAvailableCourier) {
			t.Fatalf("expected ErrNoAvailableCourier, got %v", err)
		}
	})

	t.Run("factory_error", func(t *testing.T) {
		t.Parallel()
		expectedErr := errors.New("bad transport")
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()
		tx := &fakeTx{}
		txManager := NewMocktxManager(ctrl)
		txManager.EXPECT().BeginTx(gomock.Any(), gomock.Any()).Return(tx, nil)

		courierRepo := NewMockcourierRepository(ctrl)
		courierRepo.EXPECT().GetAvailableForUpdate(gomock.Any(), tx).
			Return(&model.Courier{ID: 1, TransportType: "unknown"}, nil)
		courierRepo.EXPECT().ReleaseOverdueCouriers(gomock.Any(), gomock.Any()).AnyTimes()

		factory := NewMockdeadlineFactory(ctrl)
		factory.EXPECT().Deadline(gomock.Any(), gomock.Any()).
			Return(time.Time{}, expectedErr)

		service := NewService(txManager, courierRepo, NewMockdeliveryRepository(ctrl), factory, nil)
		if _, err := service.Assign(context.Background(), "order"); !errors.Is(err, expectedErr) {
			t.Fatalf("expected %v, got %v", expectedErr, err)
		}
	})

	t.Run("create_delivery_error", func(t *testing.T) {
		t.Parallel()
		expectedErr := errors.New("create fail")
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()
		tx := &fakeTx{}
		txManager := NewMocktxManager(ctrl)
		txManager.EXPECT().BeginTx(gomock.Any(), gomock.Any()).Return(tx, nil)

		courierRepo := NewMockcourierRepository(ctrl)
		courierRepo.EXPECT().GetAvailableForUpdate(gomock.Any(), tx).
			Return(&model.Courier{ID: 1, TransportType: model.CourierTransportTypeOnFoot}, nil)
		courierRepo.EXPECT().ReleaseOverdueCouriers(gomock.Any(), gomock.Any()).AnyTimes()

		deliveryRepo := NewMockdeliveryRepository(ctrl)
		deliveryRepo.EXPECT().Create(gomock.Any(), tx, gomock.Any()).
			Return(nil, expectedErr)

		factory := NewMockdeadlineFactory(ctrl)
		factory.EXPECT().Deadline(model.CourierTransportTypeOnFoot, gomock.Any()).
			DoAndReturn(func(_ model.CourierTransportType, now time.Time) (time.Time, error) {
				return now, nil
			})

		service := NewService(txManager, courierRepo, deliveryRepo, factory, nil)
		if _, err := service.Assign(context.Background(), "order"); !errors.Is(err, expectedErr) {
			t.Fatalf("expected %v, got %v", expectedErr, err)
		}
	})

	t.Run("update_status_error", func(t *testing.T) {
		t.Parallel()
		expectedErr := errors.New("update fail")
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()
		tx := &fakeTx{}
		txManager := NewMocktxManager(ctrl)
		txManager.EXPECT().BeginTx(gomock.Any(), gomock.Any()).Return(tx, nil)

		courierRepo := NewMockcourierRepository(ctrl)
		courierRepo.EXPECT().GetAvailableForUpdate(gomock.Any(), tx).
			Return(&model.Courier{ID: 1, TransportType: model.CourierTransportTypeOnFoot}, nil)
		courierRepo.EXPECT().UpdateStatus(gomock.Any(), tx, 1, model.CourierStatusBusy).Return(expectedErr)
		courierRepo.EXPECT().ReleaseOverdueCouriers(gomock.Any(), gomock.Any()).AnyTimes()

		deliveryRepo := NewMockdeliveryRepository(ctrl)
		deliveryRepo.EXPECT().Create(gomock.Any(), tx, gomock.Any()).
			Return(&model.Delivery{}, nil)

		factory := NewMockdeadlineFactory(ctrl)
		factory.EXPECT().Deadline(model.CourierTransportTypeOnFoot, gomock.Any()).
			DoAndReturn(func(_ model.CourierTransportType, now time.Time) (time.Time, error) {
				return now, nil
			})

		service := NewService(txManager, courierRepo, deliveryRepo, factory, nil)
		if _, err := service.Assign(context.Background(), "order"); !errors.Is(err, expectedErr) {
			t.Fatalf("expected %v, got %v", expectedErr, err)
		}
	})

	t.Run("commit_error", func(t *testing.T) {
		t.Parallel()
		commitTx := &fakeTx{commitErr: errors.New("commit boom")}
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		txManager := NewMocktxManager(ctrl)
		txManager.EXPECT().BeginTx(gomock.Any(), gomock.Any()).Return(commitTx, nil)

		courierRepo := NewMockcourierRepository(ctrl)
		courierRepo.EXPECT().GetAvailableForUpdate(gomock.Any(), commitTx).
			Return(&model.Courier{ID: 1, TransportType: model.CourierTransportTypeOnFoot}, nil)
		courierRepo.EXPECT().UpdateStatus(gomock.Any(), commitTx, 1, model.CourierStatusBusy).Return(nil)
		courierRepo.EXPECT().ReleaseOverdueCouriers(gomock.Any(), gomock.Any()).AnyTimes()

		deliveryRepo := NewMockdeliveryRepository(ctrl)
		deliveryRepo.EXPECT().Create(gomock.Any(), commitTx, gomock.Any()).
			Return(&model.Delivery{}, nil)

		factory := NewMockdeadlineFactory(ctrl)
		factory.EXPECT().Deadline(model.CourierTransportTypeOnFoot, gomock.Any()).
			DoAndReturn(func(_ model.CourierTransportType, now time.Time) (time.Time, error) {
				return now, nil
			})

		service := NewService(txManager, courierRepo, deliveryRepo, factory, nil)
		if _, err := service.Assign(context.Background(), "order"); !errors.Is(err, commitTx.commitErr) {
			t.Fatalf("expected commit error, got %v", err)
		}
		if !commitTx.committed {
			t.Fatalf("expected commit attempt")
		}
	})
}

func TestService_Unassign(t *testing.T) {
	t.Parallel()

	t.Run("success", func(t *testing.T) {
		t.Parallel()
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()
		tx := &fakeTx{}

		txManager := NewMocktxManager(ctrl)
		txManager.EXPECT().BeginTx(gomock.Any(), gomock.Any()).Return(tx, nil)

		courierRepo := NewMockcourierRepository(ctrl)
		courierRepo.EXPECT().UpdateStatus(gomock.Any(), tx, 2, model.CourierStatusAvailable).Return(nil)
		courierRepo.EXPECT().ReleaseOverdueCouriers(gomock.Any(), gomock.Any()).AnyTimes()

		deliveryRepo := NewMockdeliveryRepository(ctrl)
		deliveryRepo.EXPECT().DeleteByOrderID(gomock.Any(), tx, "order-2").
			Return(&model.Delivery{OrderID: "order-2", CourierID: 2}, nil)

		service := NewService(txManager, courierRepo, deliveryRepo, NewMockdeadlineFactory(ctrl), nil)
		result, err := service.Unassign(context.Background(), "order-2")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if result.OrderID != "order-2" || result.CourierID != 2 {
			t.Fatalf("unexpected result: %+v", result)
		}
		if !tx.committed || !tx.rolledBack {
			t.Fatalf("expected tx lifecycle to be executed")
		}
	})

	t.Run("order_id_required", func(t *testing.T) {
		t.Parallel()
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()
		service := NewService(NewMocktxManager(ctrl), NewMockcourierRepository(ctrl), NewMockdeliveryRepository(ctrl), NewMockdeadlineFactory(ctrl), nil)
		if _, err := service.Unassign(context.Background(), ""); !errors.Is(err, ErrOrderIDRequired) {
			t.Fatalf("expected ErrOrderIDRequired, got %v", err)
		}
	})

	t.Run("begin_error", func(t *testing.T) {
		t.Parallel()
		expectedErr := errors.New("begin fail")
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()
		txManager := NewMocktxManager(ctrl)
		txManager.EXPECT().BeginTx(gomock.Any(), gomock.Any()).Return(nil, expectedErr)

		service := NewService(txManager, NewMockcourierRepository(ctrl), NewMockdeliveryRepository(ctrl), NewMockdeadlineFactory(ctrl), nil)
		if _, err := service.Unassign(context.Background(), "order"); !errors.Is(err, expectedErr) {
			t.Fatalf("expected %v, got %v", expectedErr, err)
		}
	})

	t.Run("delivery_not_found", func(t *testing.T) {
		t.Parallel()
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()
		tx := &fakeTx{}
		txManager := NewMocktxManager(ctrl)
		txManager.EXPECT().BeginTx(gomock.Any(), gomock.Any()).Return(tx, nil)

		courierRepo := NewMockcourierRepository(ctrl)
		courierRepo.EXPECT().ReleaseOverdueCouriers(gomock.Any(), gomock.Any()).AnyTimes()

		deliveryRepo := NewMockdeliveryRepository(ctrl)
		deliveryRepo.EXPECT().DeleteByOrderID(gomock.Any(), tx, "order").
			Return(nil, model.ErrDeliveryNotFound)

		service := NewService(txManager, courierRepo, deliveryRepo, NewMockdeadlineFactory(ctrl), nil)
		if _, err := service.Unassign(context.Background(), "order"); !errors.Is(err, ErrDeliveryNotFound) {
			t.Fatalf("expected ErrDeliveryNotFound, got %v", err)
		}
	})

	t.Run("update_status_error", func(t *testing.T) {
		t.Parallel()
		expectedErr := errors.New("update fail")
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()
		tx := &fakeTx{}

		txManager := NewMocktxManager(ctrl)
		txManager.EXPECT().BeginTx(gomock.Any(), gomock.Any()).Return(tx, nil)

		courierRepo := NewMockcourierRepository(ctrl)
		courierRepo.EXPECT().UpdateStatus(gomock.Any(), tx, 1, model.CourierStatusAvailable).Return(expectedErr)
		courierRepo.EXPECT().ReleaseOverdueCouriers(gomock.Any(), gomock.Any()).AnyTimes()

		deliveryRepo := NewMockdeliveryRepository(ctrl)
		deliveryRepo.EXPECT().DeleteByOrderID(gomock.Any(), tx, "order").
			Return(&model.Delivery{CourierID: 1, OrderID: "order"}, nil)

		service := NewService(txManager, courierRepo, deliveryRepo, NewMockdeadlineFactory(ctrl), nil)
		if _, err := service.Unassign(context.Background(), "order"); !errors.Is(err, expectedErr) {
			t.Fatalf("expected %v, got %v", expectedErr, err)
		}
	})

	t.Run("commit_error", func(t *testing.T) {
		t.Parallel()
		tx := &fakeTx{commitErr: errors.New("commit fail")}
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		txManager := NewMocktxManager(ctrl)
		txManager.EXPECT().BeginTx(gomock.Any(), gomock.Any()).Return(tx, nil)

		courierRepo := NewMockcourierRepository(ctrl)
		courierRepo.EXPECT().UpdateStatus(gomock.Any(), tx, 3, model.CourierStatusAvailable).Return(nil)
		courierRepo.EXPECT().ReleaseOverdueCouriers(gomock.Any(), gomock.Any()).AnyTimes()

		deliveryRepo := NewMockdeliveryRepository(ctrl)
		deliveryRepo.EXPECT().DeleteByOrderID(gomock.Any(), tx, "order").
			Return(&model.Delivery{OrderID: "order", CourierID: 3}, nil)

		service := NewService(txManager, courierRepo, deliveryRepo, NewMockdeadlineFactory(ctrl), nil)
		if _, err := service.Unassign(context.Background(), "order"); !errors.Is(err, tx.commitErr) {
			t.Fatalf("expected commit error, got %v", err)
		}
	})
}

func TestService_StartOverdueWatcher(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithCancel(context.Background())
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	repo := NewMockcourierRepository(ctrl)
	svc := &Service{
		courierRepo: repo,
		log:         slog.New(slog.NewTextHandler(io.Discard, nil)),
	}

	done := make(chan struct{})
	go func() {
		svc.StartOverdueWatcher(ctx, 5*time.Millisecond)
		close(done)
	}()

	wait := time.NewTimer(200 * time.Millisecond)
	called := false
	repo.EXPECT().ReleaseOverdueCouriers(gomock.Any(), gomock.Any()).
		DoAndReturn(func(context.Context, time.Time) (int64, error) {
			called = true
			return 1, nil
		}).
		MinTimes(1)
	for !called {
		select {
		case <-wait.C:
			t.Fatal("watcher did not tick")
		default:
			time.Sleep(2 * time.Millisecond)
		}
	}

	cancel()
	select {
	case <-done:
	case <-time.After(200 * time.Millisecond):
		t.Fatal("watcher did not stop after context cancel")
	}
}
