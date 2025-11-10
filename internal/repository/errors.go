package repository

import "errors"

var (
	ErrCourierNotFound = errors.New("courier not found")
	ErrPhoneExists     = errors.New("prone already exists")
)
