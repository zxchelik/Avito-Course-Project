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
	ID        int           `json:"id"`
	Name      string        `json:"name"`
	Phone     string        `json:"phone"`
	Status    CourierStatus `json:"status"`
	CreatedAt time.Time     `json:"-"`
	UpdatedAt time.Time     `json:"-"`
}

type CourierDB struct {
	ID        int           `json:"id"`
	Name      string        `json:"name"`
	Phone     string        `json:"phone"`
	Status    CourierStatus `json:"status"`
	CreatedAt time.Time     `json:"created_at,omitempty"`
	UpdatedAt time.Time     `json:"updated_at,omitempty"`
}

type CourierCreate struct {
	Name  string `json:"name"`
	Phone string `json:"phone"`
}

type CourierUpdate struct {
	ID     int           `json:"id"`
	Name   string        `json:"name"`
	Phone  string        `json:"phone"`
	Status CourierStatus `json:"status"`
}
