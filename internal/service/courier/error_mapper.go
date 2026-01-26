package courier

import (
	"errors"

	"github.com/Avito-courses/course-go-avito-zxchelik.git/internal/model"
)

func mapRepositoryError(err error) error {
	switch {
	case errors.Is(err, model.ErrCourierNotFound):
		return ErrCourierNotFound
	case errors.Is(err, model.ErrPhoneExists):
		return ErrPhoneExists
	default:
		return err
	}
}
