package delivery

import (
	"errors"

	"github.com/Avito-courses/course-go-avito-zxchelik.git/internal/model"
)

var (
	ErrOrderIDRequired      = errors.New("order_id is required")
	ErrNoAvailableCourier   = model.ErrNoAvailableCourier
	ErrDeliveryNotFound     = model.ErrDeliveryNotFound
	ErrInvalidTransportType = errors.New("invalid transport type")
)
