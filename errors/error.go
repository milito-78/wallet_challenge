package errors

import (
	stderrors "errors"

	"github.com/pkg/errors"
)

func Is(err, target error) bool { return errors.Is(err, target) }

func As(err error, target any) bool { return errors.As(err, target) }

func New(message string) error {
	return stderrors.New(message)
}
