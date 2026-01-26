package courier

import (
	"context"

	"github.com/Avito-courses/course-go-avito-zxchelik.git/internal/model"
)

type courierRepository interface {
	Create(ctx context.Context, courier *model.Courier) (*model.Courier, error)
	Get(ctx context.Context, id int) (*model.Courier, error)
	GetAll(ctx context.Context) ([]*model.Courier, error)
	Update(ctx context.Context, courier *model.Courier) (*model.Courier, error)
}
