package delivery

import (
	"context"
	"time"

	"github.com/Avito-courses/course-go-avito-zxchelik.git/internal/model"
	"github.com/jackc/pgx/v5"
)

type courierRepository interface {
	GetAvailableForUpdate(ctx context.Context, tx pgx.Tx) (*model.Courier, error)
	UpdateStatus(ctx context.Context, tx pgx.Tx, courierID int, status model.CourierStatus) error
	ReleaseOverdueCouriers(ctx context.Context, now time.Time) (int64, error)
}

type deliveryRepository interface {
	Create(ctx context.Context, tx pgx.Tx, delivery *model.Delivery) (*model.Delivery, error)
	DeleteByOrderID(ctx context.Context, tx pgx.Tx, orderID string) (*model.Delivery, error)
	GetByOrderID(ctx context.Context, tx pgx.Tx, orderID string) (*model.Delivery, error)
}

type deadlineFactory interface {
	Deadline(transportType model.CourierTransportType, nowTime time.Time) (time.Time, error)
}

type txManager interface {
	BeginTx(ctx context.Context, txOptions pgx.TxOptions) (pgx.Tx, error)
}
