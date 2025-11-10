package service

import "errors"

var (
	ErrCourierNotFound = errors.New("courier not found")
	ErrPhoneExists     = errors.New("phone already exists")
	ErrArgumentMissing = errors.New("name and phone are required")
	ErrInvalidId       = errors.New("invalid id")
)
