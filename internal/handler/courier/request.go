package courier

import "github.com/Avito-courses/course-go-avito-zxchelik.git/internal/model"

type courierCreateRequest struct {
	Name          string                     `json:"name"`
	Phone         string                     `json:"phone"`
	TransportType model.CourierTransportType `json:"transport_type"`
}

func (r courierCreateRequest) toModel() model.CourierCreate {
	return model.CourierCreate{
		Name:          r.Name,
		Phone:         r.Phone,
		TransportType: r.TransportType,
	}
}

type courierUpdateRequest struct {
	ID            int                        `json:"id"`
	Name          string                     `json:"name"`
	Phone         string                     `json:"phone"`
	Status        model.CourierStatus        `json:"status"`
	TransportType model.CourierTransportType `json:"transport_type"`
}

func (r courierUpdateRequest) toModel() model.CourierUpdate {
	return model.CourierUpdate{
		ID:            r.ID,
		Name:          r.Name,
		Phone:         r.Phone,
		Status:        r.Status,
		TransportType: r.TransportType,
	}
}
