package courier

import "github.com/Avito-courses/course-go-avito-zxchelik.git/internal/model"

type courierResponse struct {
	ID     int                 `json:"id"`
	Name   string              `json:"name"`
	Phone  string              `json:"phone"`
	Status model.CourierStatus `json:"status"`
}

func newCourierResponse(courier *model.CourierDB) courierResponse {
	return courierResponse{
		ID:     courier.ID,
		Name:   courier.Name,
		Phone:  courier.Phone,
		Status: courier.Status,
	}
}

func newCourierResponseList(couriers []*model.CourierDB) []courierResponse {
	result := make([]courierResponse, 0, len(couriers))
	for _, courier := range couriers {
		result = append(result, newCourierResponse(courier))
	}
	return result
}
