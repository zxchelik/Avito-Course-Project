package service

import (
	"context"
	"github.com/Avito-courses/course-go-avito-zxchelik.git/internal/model"
)

type courierRepository interface {
	Create(ctx context.Context, courier *model.CourierDB) (*model.CourierDB, error)
	Get(ctx context.Context, id int) (*model.CourierDB, error)
	GetAll(ctx context.Context) ([]*model.CourierDB, error)
	Update(ctx context.Context, courier *model.CourierDB) (*model.CourierDB, error)
}
