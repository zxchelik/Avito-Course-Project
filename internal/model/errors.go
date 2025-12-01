package model

import "errors"

var (
	ErrCourierNotFound = errors.New("courier not found")
	ErrPhoneExists     = errors.New("phone already exists")
)
