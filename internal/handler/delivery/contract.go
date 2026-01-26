package delivery

import (
	"context"

	deliveryservice "github.com/Avito-courses/course-go-avito-zxchelik.git/internal/service/delivery"
)

type deliveryUsecase interface {
	Assign(ctx context.Context, orderID string) (*deliveryservice.AssignmentResult, error)
	Unassign(ctx context.Context, orderID string) (*deliveryservice.UnassignResult, error)
}
