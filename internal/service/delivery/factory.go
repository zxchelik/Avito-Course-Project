package delivery

import (
	"time"

	"github.com/Avito-courses/course-go-avito-zxchelik.git/internal/model"
)

type DeliveryTimeFactory struct{}

func NewDeliveryTimeFactory() *DeliveryTimeFactory {
	return &DeliveryTimeFactory{}
}

func (f *DeliveryTimeFactory) Deadline(transportType model.CourierTransportType, nowTime time.Time) (time.Time, error) {
	switch transportType {
	case model.CourierTransportTypeOnFoot:
		return nowTime.Add(30 * time.Minute), nil
	case model.CourierTransportTypeScooter:
		return nowTime.Add(15 * time.Minute), nil
	case model.CourierTransportTypeCar:
		return nowTime.Add(5 * time.Minute), nil
	default:
		return time.Time{}, ErrInvalidTransportType
	}
}
