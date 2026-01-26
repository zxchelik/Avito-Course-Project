package courier

import (
	"errors"

	"github.com/Avito-courses/course-go-avito-zxchelik.git/internal/model"
)

var (
	ErrCourierNotFound      = model.ErrCourierNotFound
	ErrPhoneExists          = model.ErrPhoneExists
	ErrArgumentMissing      = errors.New("name and phone are required")
	ErrInvalidId            = errors.New("invalid id")
	ErrInvalidTransportType = errors.New("invalid transport type")
)
