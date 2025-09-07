package pkg

import (
	"errors"
	"fmt"
)

type ErrorCode int

const (
	ErrorTypeInternal        ErrorCode = iota
	ErrorTypeUnauthenticated           // For authentication failures
	ErrorTypeForbidden                 // For authorization failures
	ErrorTypeNotFound                  // For resource not found
	ErrorTypeBadRequest                // For invalid request
	ErrorTypeValidation                // For unprocessable request data
)

type Error struct {
	Message  string `json:"message"`
	Origin   error  `json:"origin"`
	Sentinel error  `json:"sentinel"`
	Metadata map[string][]any
	Code     ErrorCode
}

func NewError(message string, code ErrorCode, sentinel error, err error) *Error {
	if message == "" {
		message = sentinel.Error()
	}

	return &Error{
		Message:  message,
		Origin:   err,
		Sentinel: sentinel,
		Metadata: map[string][]any{},
		Code:     code,
	}
}

func (e *Error) Error() string {
	var inner error
	if e.Origin != nil {
		inner = e.Origin
	} else if e.Sentinel != nil {
		inner = e.Sentinel
	} else {
		return e.Message
	}

	return fmt.Sprintf("%s ===> %s", e.Message, inner)
}

func (e *Error) Unwrap() error {
	return e.Sentinel
}

func (e *Error) SetMetadata(key string, value any) {
	e.Metadata[key] = []any{value}
}

func (e *Error) AddMetadata(key string, value any) {
	e.Metadata[key] = append(e.Metadata[key], value)
}

func (e *Error) GetMetadata(key string) any {
	return e.Metadata[key]
}

func (e *Error) GetMetadataOrDefault(key string, defaultValue any) any {
	if value, ok := e.Metadata[key]; ok {
		return value
	}
	return defaultValue
}

func (e *Error) ValidationMessage() map[string][]string {
	return nil
}

func (e *Error) GetOrigin() error {
	return e.Origin
}

func (e *Error) GetSentinel() error {
	return e.Sentinel
}

func (e *Error) IsSentinel(err error) bool {
	return errors.Is(e.Sentinel, err)
}

func IsSentinelError(err error, sentinelError error) bool {
	if err == nil {
		return false
	}
	var customType *Error

	switch {
	case errors.As(err, &customType):
		return errors.Is(customType.Sentinel, sentinelError)
	default:
		return errors.Is(err, sentinelError)
	}
}

func IsNotSentinelError(err error, sentinelError error) bool {
	return !IsSentinelError(err, sentinelError)
}
