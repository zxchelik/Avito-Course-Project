package model

import (
	"time"
)

type CourierStatus string
type CourierTransportType string

const (
	CourierStatusAvailable CourierStatus = "available"
	CourierStatusBusy      CourierStatus = "busy"
	CourierStatusPaused    CourierStatus = "paused"

	CourierTransportTypeOnFoot  CourierTransportType = "on_foot"
	CourierTransportTypeCar     CourierTransportType = "car"
	CourierTransportTypeScooter CourierTransportType = "scooter"
)

type Courier struct {
	ID            int
	Name          string
	Phone         string
	Status        CourierStatus
	TransportType CourierTransportType
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

type CourierCreate struct {
	Name          string
	Phone         string
	TransportType CourierTransportType
}

type CourierUpdate struct {
	ID            int
	Name          string
	Phone         string
	Status        CourierStatus
	TransportType CourierTransportType
}
