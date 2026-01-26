package courier

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/Avito-courses/course-go-avito-zxchelik.git/internal/model"
	sq "github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	tableCourier = "couriers"
	idRow        = "id"
	nameRow      = "name"
	phoneRow     = "phone"
	statusRow    = "status"
	transportRow = "transport_type"
)

type CourierRepository struct {
	pool *pgxpool.Pool
}

func NewCourierRepository(pool *pgxpool.Pool) *CourierRepository {
	return &CourierRepository{pool: pool}
}

func (repo *CourierRepository) Create(ctx context.Context, courier *model.Courier) (*model.Courier, error) {
	var result model.Courier

	psql := sq.StatementBuilder.PlaceholderFormat(sq.Dollar)
	query, args, err := psql.
		Insert(tableCourier).
		Columns(nameRow, phoneRow, statusRow, transportRow).
		Values(courier.Name, courier.Phone, model.CourierStatusAvailable, courier.TransportType).
		Suffix("RETURNING id, name, phone, status, transport_type").
		ToSql()
	if err != nil {
		return nil, err
	}
	err = repo.pool.QueryRow(ctx, query, args...).Scan(
		&result.ID,
		&result.Name,
		&result.Phone,
		&result.Status,
		&result.TransportType,
	)
	if err != nil {
		if strings.Contains(err.Error(), "duplicate key value") {
			return nil, model.ErrPhoneExists
		}
		return nil, err
	}

	return &result, nil
}

func (repo *CourierRepository) Get(ctx context.Context, id int) (*model.Courier, error) {
	var result model.Courier
	psql := sq.StatementBuilder.PlaceholderFormat(sq.Dollar)

	query, args, err := psql.Select(idRow, nameRow, phoneRow, statusRow, transportRow).
		From(tableCourier).
		Where(sq.Eq{idRow: id}).
		ToSql()

	if err != nil {
		return nil, err
	}

	err = repo.pool.QueryRow(ctx, query, args...).Scan(
		&result.ID,
		&result.Name,
		&result.Phone,
		&result.Status,
		&result.TransportType,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, model.ErrCourierNotFound
		}
		return nil, err
	}

	return &result, nil
}

func (repo *CourierRepository) GetAll(ctx context.Context) ([]*model.Courier, error) {
	var result []*model.Courier
	psql := sq.StatementBuilder.PlaceholderFormat(sq.Dollar)

	query, args, err := psql.Select(idRow, nameRow, phoneRow, statusRow, transportRow).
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
		var courier model.Courier
		err = rows.Scan(&courier.ID, &courier.Name, &courier.Phone, &courier.Status, &courier.TransportType)
		if err != nil {
			return nil, err
		}
		result = append(result, &courier)
	}
	return result, nil
}

func (repo *CourierRepository) Update(ctx context.Context, courier *model.Courier) (*model.Courier, error) {
	var result model.Courier

	psql := sq.StatementBuilder.PlaceholderFormat(sq.Dollar)

	query, args, err := psql.Update(tableCourier).
		Set(nameRow, courier.Name).
		Set(phoneRow, courier.Phone).
		Set(statusRow, courier.Status).
		Set(transportRow, courier.TransportType).
		Where(sq.Eq{idRow: courier.ID}).
		Suffix("RETURNING id, name, phone, status, transport_type").
		ToSql()
	if err != nil {
		return nil, err
	}

	err = repo.pool.QueryRow(ctx, query, args...).Scan(
		&result.ID,
		&result.Name,
		&result.Phone,
		&result.Status,
		&result.TransportType,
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

func (repo *CourierRepository) GetAvailableForUpdate(ctx context.Context, tx pgx.Tx) (*model.Courier, error) {
	query := `
SELECT c.id, c.name, c.phone, c.status, c.transport_type
FROM couriers c
WHERE c.status = $1
ORDER BY c.id
FOR UPDATE SKIP LOCKED
LIMIT 1
`

	var result model.Courier
	err := tx.QueryRow(ctx, query, model.CourierStatusAvailable).Scan(
		&result.ID,
		&result.Name,
		&result.Phone,
		&result.Status,
		&result.TransportType,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, model.ErrNoAvailableCourier
		}
		return nil, err
	}

	return &result, nil
}

func (repo *CourierRepository) UpdateStatus(ctx context.Context, tx pgx.Tx, courierID int, status model.CourierStatus) error {
	psql := sq.StatementBuilder.PlaceholderFormat(sq.Dollar)
	query, args, err := psql.Update(tableCourier).
		Set(statusRow, status).
		Where(sq.Eq{idRow: courierID}).
		ToSql()
	if err != nil {
		return err
	}

	commandTag, err := tx.Exec(ctx, query, args...)
	if err != nil {
		return err
	}

	if commandTag.RowsAffected() == 0 {
		return model.ErrCourierNotFound
	}

	return nil
}

func (repo *CourierRepository) ReleaseOverdueCouriers(ctx context.Context, now time.Time) (int64, error) {
	query := `
UPDATE couriers
SET status = $1, updated_at = NOW()
WHERE status = $2
  AND id IN (
      SELECT courier_id
      FROM delivery
      GROUP BY courier_id
      HAVING MAX(deadline) < $3
  )
`
	tag, err := repo.pool.Exec(ctx, query, model.CourierStatusAvailable, model.CourierStatusBusy, now)
	if err != nil {
		return 0, err
	}

	return tag.RowsAffected(), nil
}
