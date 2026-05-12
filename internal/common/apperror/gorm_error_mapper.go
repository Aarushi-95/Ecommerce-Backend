package apperror

import (
	"errors"

	"gorm.io/gorm"
)

// MapGORMError converts GORM-specific errors into domain AppErrors.
// This isolates the persistence layer error vocabulary from the domain layer.
func MapGORMError(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return NewNotFoundError("resource not found")
	}
	return err
}

// MapGORMErrorWithMessage converts GORM errors with a custom not-found message.
func MapGORMErrorWithMessage(err error, notFoundMsg string) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return NewNotFoundError(notFoundMsg)
	}
	return err
}
