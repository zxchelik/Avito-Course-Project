package model

import (
	"time"
)

type CourierStatus string

const (
	CourierStatusAvailable CourierStatus = "available"
	CourierStatusBusy      CourierStatus = "busy"
	CourierStatusPaused    CourierStatus = "paused"
)

type Courier struct {
	ID        int
	Name      string
	Phone     string
	Status    CourierStatus
	CreatedAt time.Time
	UpdatedAt time.Time
}

type CourierDB struct {
	ID        int
	Name      string
	Phone     string
	Status    CourierStatus
	CreatedAt time.Time
	UpdatedAt time.Time
}

type CourierCreate struct {
	Name  string
	Phone string
}

type CourierUpdate struct {
	ID     int
	Name   string
	Phone  string
	Status CourierStatus
}
