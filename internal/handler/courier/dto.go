package courier

import "github.com/Avito-courses/course-go-avito-zxchelik.git/internal/model"

type courierResponse struct {
	ID            int                        `json:"id"`
	Name          string                     `json:"name"`
	Phone         string                     `json:"phone"`
	Status        model.CourierStatus        `json:"status"`
	TransportType model.CourierTransportType `json:"transport_type"`
}

func newCourierResponse(courier *model.Courier) courierResponse {
	return courierResponse{
		ID:            courier.ID,
		Name:          courier.Name,
		Phone:         courier.Phone,
		Status:        courier.Status,
		TransportType: courier.TransportType,
	}
}

func newCourierResponseList(couriers []*model.Courier) []courierResponse {
	result := make([]courierResponse, 0, len(couriers))
	for _, courier := range couriers {
		result = append(result, newCourierResponse(courier))
	}
	return result
}
