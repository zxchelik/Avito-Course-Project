package courier

import (
	"context"

	"github.com/Avito-courses/course-go-avito-zxchelik.git/internal/model"
)

type courierService interface {
	Create(ctx context.Context, data model.CourierCreate) (*model.Courier, error)
	Get(ctx context.Context, id int) (*model.Courier, error)
	GetAll(ctx context.Context) ([]*model.Courier, error)
	Update(ctx context.Context, data model.CourierUpdate) (*model.Courier, error)
}
