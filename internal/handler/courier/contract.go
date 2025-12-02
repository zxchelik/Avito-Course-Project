package courier

import (
	"context"
	"github.com/Avito-courses/course-go-avito-zxchelik.git/internal/model"
)

type courierService interface {
	Create(ctx context.Context, data model.CourierCreate) (*model.CourierDB, error)
	Get(ctx context.Context, id int) (*model.CourierDB, error)
	GetAll(ctx context.Context) ([]*model.CourierDB, error)
	Update(ctx context.Context, data model.CourierUpdate) (*model.CourierDB, error)
}
