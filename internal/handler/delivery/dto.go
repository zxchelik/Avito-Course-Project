package delivery

import (
	"time"

	deliveryservice "github.com/Avito-courses/course-go-avito-zxchelik.git/internal/service/delivery"
)

type assignResponse struct {
	CourierID        int    `json:"courier_id"`
	OrderID          string `json:"order_id"`
	TransportType    string `json:"transport_type"`
	DeliveryDeadline string `json:"delivery_deadline"`
}

type unassignResponse struct {
	OrderID   string `json:"order_id"`
	Status    string `json:"status"`
	CourierID int    `json:"courier_id"`
}

func newAssignResponse(result *deliveryservice.AssignmentResult) assignResponse {
	return assignResponse{
		CourierID:        result.CourierID,
		OrderID:          result.OrderID,
		TransportType:    string(result.TransportType),
		DeliveryDeadline: result.DeliveryDeadline.UTC().Format(time.RFC3339),
	}
}

func newUnassignResponse(result *deliveryservice.UnassignResult) unassignResponse {
	return unassignResponse{
		OrderID:   result.OrderID,
		Status:    "unassigned",
		CourierID: result.CourierID,
	}
}
