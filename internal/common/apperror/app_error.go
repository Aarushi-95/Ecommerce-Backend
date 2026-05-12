package apperror

import (
	"errors"
	"net/http"
)

// AppError is the core interface every domain error must implement.
type AppError interface {
	Error() string
	StatusCode() int
}

// BaseError is the embeddable implementation of AppError.
type BaseError struct {
	Code    int
	Message string
}

func (e *BaseError) Error() string   { return e.Message }
func (e *BaseError) StatusCode() int { return e.Code }

// NewBaseError creates a new BaseError.
func NewBaseError(message string, code int) *BaseError {
	return &BaseError{Message: message, Code: code}
}

// ----- Concrete error types -----

// NotFoundError is returned when a requested resource cannot be found.
type NotFoundError struct{ *BaseError }

func NewNotFoundError(message string) *NotFoundError {
	return &NotFoundError{NewBaseError(message, http.StatusNotFound)}
}

// BadRequestError is returned when the caller sends invalid input.
type BadRequestError struct{ *BaseError }

func NewBadRequestError(message string) *BadRequestError {
	return &BadRequestError{NewBaseError(message, http.StatusBadRequest)}
}

// UnauthorizedError is returned when the caller is not authenticated.
type UnauthorizedError struct{ *BaseError }

func NewUnauthorizedError(message string) *UnauthorizedError {
	return &UnauthorizedError{NewBaseError(message, http.StatusUnauthorized)}
}

// ForbiddenError is returned when the caller lacks permission.
type ForbiddenError struct{ *BaseError }

func NewForbiddenError(message string) *ForbiddenError {
	return &ForbiddenError{NewBaseError(message, http.StatusForbidden)}
}

// ConflictError is returned for resource conflicts (e.g. duplicate email).
type ConflictError struct{ *BaseError }

func NewConflictError(message string) *ConflictError {
	return &ConflictError{NewBaseError(message, http.StatusConflict)}
}

// InternalServerError is returned for unexpected server-side failures.
type InternalServerError struct{ *BaseError }

func NewInternalServerError(message string) *InternalServerError {
	return &InternalServerError{NewBaseError(message, http.StatusInternalServerError)}
}

// UnprocessableEntityError is returned when business-rule validation fails.
type UnprocessableEntityError struct{ *BaseError }

func NewUnprocessableEntityError(message string) *UnprocessableEntityError {
	return &UnprocessableEntityError{NewBaseError(message, http.StatusUnprocessableEntity)}
}

// ----- Helper -----

// IsNotFound reports whether err is (or wraps) a NotFoundError.
func IsNotFound(err error) bool {
	var target *NotFoundError
	return errors.As(err, &target)
}

// IsBadRequest reports whether err is (or wraps) a BadRequestError.
func IsBadRequest(err error) bool {
	var target *BadRequestError
	return errors.As(err, &target)
}

// IsConflict reports whether err is (or wraps) a ConflictError.
func IsConflict(err error) bool {
	var target *ConflictError
	return errors.As(err, &target)
}

// IsUnauthorized reports whether err is (or wraps) an UnauthorizedError.
func IsUnauthorized(err error) bool {
	var target *UnauthorizedError
	return errors.As(err, &target)
}

// IsForbidden reports whether err is (or wraps) a ForbiddenError.
func IsForbidden(err error) bool {
	var target *ForbiddenError
	return errors.As(err, &target)
}
