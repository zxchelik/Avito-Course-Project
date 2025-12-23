package model

import "time"

type Delivery struct {
	ID         int
	CourierID  int
	OrderID    string
	AssignedAt time.Time
	Deadline   time.Time
}
