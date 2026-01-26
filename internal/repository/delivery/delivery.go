package delivery

import (
	"context"
	"errors"

	"github.com/Avito-courses/course-go-avito-zxchelik.git/internal/model"
	sq "github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	tableDelivery = "delivery"
	idRow         = "id"
	courierRow    = "courier_id"
	orderRow      = "order_id"
	assignedRow   = "assigned_at"
	deadlineRow   = "deadline"
)

type DeliveryRepository struct {
	pool *pgxpool.Pool
}

func NewDeliveryRepository(pool *pgxpool.Pool) *DeliveryRepository {
	return &DeliveryRepository{pool: pool}
}

func (r *DeliveryRepository) Create(ctx context.Context, tx pgx.Tx, delivery *model.Delivery) (*model.Delivery, error) {
	var result model.Delivery

	psql := sq.StatementBuilder.PlaceholderFormat(sq.Dollar)
	query, args, err := psql.Insert(tableDelivery).
		Columns(courierRow, orderRow, deadlineRow).
		Values(delivery.CourierID, delivery.OrderID, delivery.Deadline).
		Suffix("RETURNING id, courier_id, order_id, assigned_at, deadline").
		ToSql()
	if err != nil {
		return nil, err
	}

	err = tx.QueryRow(ctx, query, args...).Scan(
		&result.ID,
		&result.CourierID,
		&result.OrderID,
		&result.AssignedAt,
		&result.Deadline,
	)
	if err != nil {
		return nil, err
	}

	return &result, nil
}

func (r *DeliveryRepository) DeleteByOrderID(ctx context.Context, tx pgx.Tx, orderID string) (*model.Delivery, error) {
	var result model.Delivery

	psql := sq.StatementBuilder.PlaceholderFormat(sq.Dollar)
	query, args, err := psql.Delete(tableDelivery).
		Where(sq.Eq{orderRow: orderID}).
		Suffix("RETURNING id, courier_id, order_id, assigned_at, deadline").
		ToSql()
	if err != nil {
		return nil, err
	}

	err = tx.QueryRow(ctx, query, args...).Scan(
		&result.ID,
		&result.CourierID,
		&result.OrderID,
		&result.AssignedAt,
		&result.Deadline,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, model.ErrDeliveryNotFound
		}
		return nil, err
	}

	return &result, nil
}

func (r *DeliveryRepository) GetByOrderID(ctx context.Context, tx pgx.Tx, orderID string) (*model.Delivery, error) {
	var result model.Delivery

	psql := sq.StatementBuilder.PlaceholderFormat(sq.Dollar)
	query, args, err := psql.Select(idRow, courierRow, orderRow, assignedRow, deadlineRow).
		From(tableDelivery).
		Where(sq.Eq{orderRow: orderID}).
		ToSql()
	if err != nil {
		return nil, err
	}

	err = tx.QueryRow(ctx, query, args...).Scan(
		&result.ID,
		&result.CourierID,
		&result.OrderID,
		&result.AssignedAt,
		&result.Deadline,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, model.ErrDeliveryNotFound
		}
		return nil, err
	}

	return &result, nil
}
