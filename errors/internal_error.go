package errors

import (
	"errors"
	"fmt"

	"github.com/milito-78/wallet_challenge/pkg"

	"github.com/go-playground/validator/v10"
)

var ErrorRouteNotFound = errors.New("route not found")
var ErrorDataNotFound = errors.New("data not found")
var ErrorDuplicateEntry = New("duplicate entry")

func NewInternalError(originalError error) error {
	err := pkg.NewError(
		"Internal Error",
		pkg.ErrorTypeInternal,
		originalError,
		originalError,
	)

	return err
}

func NewRouteNotFoundError() error {
	err := pkg.NewError(
		"Not Found",
		pkg.ErrorTypeNotFound,
		ErrorRouteNotFound,
		nil,
	)

	return err
}

func NewDataNotFoundError() error {
	err := pkg.NewError(
		"Not Found",
		pkg.ErrorTypeNotFound,
		ErrorDataNotFound,
		nil,
	)

	return err
}

func NewBindingRequestError(validationError validator.ValidationErrors) error {
	err := pkg.NewError(
		"Validation Error",
		pkg.ErrorTypeValidation,
		validationError,
		nil,
	)

	for _, field := range validationError {
		err.AddMetadata(field.Field(), fmt.Sprintf("failed on '%s' tag", field.Tag()))
	}

	return err
}

func NewErrorDuplicateEntry(field string) error {
	err := pkg.NewError(
		"Bad Request",
		pkg.ErrorTypeBadRequest,
		ErrorDuplicateEntry,
		nil,
	)

	err.AddMetadata("field_name", field)
	return err
}
