package errors

import (
	"errors"
	"github/spshop/wallet/pkg"
)

var ErrorRouteNotFound = errors.New("route not found")
var ErrorDataNotFound = errors.New("data not found")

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
