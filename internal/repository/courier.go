package repository

import (
	"context"
	"errors"
	"github.com/Avito-courses/course-go-avito-zxchelik.git/internal/model"
	sq "github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"strings"
)

const (
	tableCourier = "couriers"
	idRow        = "id"
	nameRow      = "name"
	phoneRow     = "phone"
	statusRow    = "status"
)

type CourierRepository struct {
	pool *pgxpool.Pool
}

func NewCourierRepository(pool *pgxpool.Pool) *CourierRepository {
	return &CourierRepository{pool: pool}
}

func (repo *CourierRepository) Create(ctx context.Context, courier *model.CourierDB) (*model.CourierDB, error) {
	var result model.CourierDB

	psql := sq.StatementBuilder.PlaceholderFormat(sq.Dollar)
	query, args, err := psql.
		Insert(tableCourier).
		Columns(nameRow, phoneRow, statusRow).
		Values(courier.Name, courier.Phone, model.CourierStatusAvailable).
		Suffix("RETURNING id, name, phone, status").
		ToSql()
	if err != nil {
		return nil, err
	}
	err = repo.pool.QueryRow(ctx, query, args...).Scan(&result.ID, &result.Name, &result.Phone, &result.Status)
	if err != nil {
		if strings.Contains(err.Error(), "duplicate key value") {
			return nil, model.ErrPhoneExists
		}
		return nil, err
	}

	return &result, nil
}

func (repo *CourierRepository) Get(ctx context.Context, id int) (*model.CourierDB, error) {
	var result model.CourierDB
	psql := sq.StatementBuilder.PlaceholderFormat(sq.Dollar)

	query, args, err := psql.Select(idRow, nameRow, phoneRow, statusRow).
		From(tableCourier).
		Where(sq.Eq{idRow: id}).
		ToSql()

	if err != nil {
		return nil, err
	}

	err = repo.pool.QueryRow(ctx, query, args...).Scan(&result.ID, &result.Name, &result.Phone, &result.Status)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, model.ErrCourierNotFound
		}
		return nil, err
	}

	return &result, nil
}

func (repo *CourierRepository) GetAll(ctx context.Context) ([]*model.CourierDB, error) {
	var result []*model.CourierDB
	psql := sq.StatementBuilder.PlaceholderFormat(sq.Dollar)

	query, args, err := psql.Select(idRow, nameRow, phoneRow, statusRow).
		From(tableCourier).
		OrderBy(idRow).
		ToSql()
	if err != nil {
		return nil, err
	}
	rows, err := repo.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var courier model.CourierDB
		err = rows.Scan(&courier.ID, &courier.Name, &courier.Phone, &courier.Status)
		if err != nil {
			return nil, err
		}
		result = append(result, &courier)
	}
	return result, nil
}

func (repo *CourierRepository) Update(ctx context.Context, courier *model.CourierDB) (*model.CourierDB, error) {
	var result model.CourierDB

	psql := sq.StatementBuilder.PlaceholderFormat(sq.Dollar)

	query, args, err := psql.Update(tableCourier).
		Set(nameRow, courier.Name).
		Set(phoneRow, courier.Phone).
		Set(statusRow, courier.Status).
		Where(sq.Eq{idRow: courier.ID}).
		Suffix("RETURNING id, name, phone, status").
		ToSql()
	if err != nil {
		return nil, err
	}

	err = repo.pool.QueryRow(ctx, query, args...).Scan(
		&result.ID,
		&result.Name,
		&result.Phone,
		&result.Status,
	)
	if err != nil {
		if strings.Contains(err.Error(), "duplicate key value") {
			return nil, model.ErrPhoneExists
		}
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, model.ErrCourierNotFound
		}
		return nil, err
	}

	return &result, nil
}
