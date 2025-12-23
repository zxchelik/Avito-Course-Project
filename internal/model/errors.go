package model

import "errors"

var (
	ErrCourierNotFound    = errors.New("courier not found")
	ErrPhoneExists        = errors.New("phone already exists")
	ErrDeliveryNotFound   = errors.New("delivery not found")
	ErrNoAvailableCourier = errors.New("no available courier")
)
