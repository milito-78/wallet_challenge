package errors

import (
	stderrors "errors"
)

func Is(err, target error) bool { return stderrors.Is(err, target) }

func As(err error, target any) bool { return stderrors.As(err, &target) }

func New(message string) error {
	return stderrors.New(message)
}
