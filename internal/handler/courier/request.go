package courier

import "github.com/Avito-courses/course-go-avito-zxchelik.git/internal/model"

type courierCreateRequest struct {
	Name  string `json:"name"`
	Phone string `json:"phone"`
}

func (r courierCreateRequest) toModel() model.CourierCreate {
	return model.CourierCreate{
		Name:  r.Name,
		Phone: r.Phone,
	}
}

type courierUpdateRequest struct {
	ID     int                 `json:"id"`
	Name   string              `json:"name"`
	Phone  string              `json:"phone"`
	Status model.CourierStatus `json:"status"`
}

func (r courierUpdateRequest) toModel() model.CourierUpdate {
	return model.CourierUpdate{
		ID:     r.ID,
		Name:   r.Name,
		Phone:  r.Phone,
		Status: r.Status,
	}
}
