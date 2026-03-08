package service

import (
	"errors"
	"fmt"
)

// Error represents a domain error from the service layer
type Error struct {
	Code    ErrorCode
	Message string
	Cause   error
}

// ErrorCode represents the type of error
type ErrorCode string

const (
	// ErrInternal represents internal/server errors
	ErrInternal ErrorCode = "INTERNAL_ERROR"
	// ErrNotFound represents resource not found errors
	ErrNotFound ErrorCode = "NOT_FOUND"
	// ErrUnavailable represents service unavailable errors (DB down, etc)
	ErrUnavailable ErrorCode = "SERVICE_UNAVAILABLE"
)

// Error implements the error interface
func (e *Error) Error() string {
	if e.Cause != nil {
		return fmt.Sprintf("[%s] %s: %v", e.Code, e.Message, e.Cause)
	}
	return fmt.Sprintf("[%s] %s", e.Code, e.Message)
}

// Unwrap returns the wrapped error
func (e *Error) Unwrap() error {
	return e.Cause
}

// IsServiceError checks if an error is a service Error
func IsServiceError(err error) (*Error, bool) {
	var se *Error
	if errors.As(err, &se) {
		return se, true
	}
	return nil, false
}

// NewInternalError creates a new internal error
func NewInternalError(message string, cause error) *Error {
	return &Error{
		Code:    ErrInternal,
		Message: message,
		Cause:   cause,
	}
}

// NewNotFoundError creates a new not found error
func NewNotFoundError(message string) *Error {
	return &Error{
		Code:    ErrNotFound,
		Message: message,
	}
}

// NewUnavailableError creates a new service unavailable error
func NewUnavailableError(message string, cause error) *Error {
	return &Error{
		Code:    ErrUnavailable,
		Message: message,
		Cause:   cause,
	}
}
