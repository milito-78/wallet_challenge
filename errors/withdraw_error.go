package errors

import (
	"github/spshop/wallet/pkg"
)

var ErrorDuplicateWithdrawTrackingNumber = New("tracking number is duplicate")
var ErrorWithdrawIsNotStartable = New("withdraw is not in startable state")
var ErrorWithdrawMaxAttempts = New("withdraw max attempts")

func NewErrorDuplicateWithdrawTrackingNumber(field string, message string) error {
	err := pkg.NewError(
		"Validation Exception",
		pkg.ErrorTypeValidation,
		ErrorDuplicateWithdrawTrackingNumber,
		nil,
	)
	err.AddMetadata(field, message)
	return err
}

func NewErrorWithdrawIsNotStartable() error {
	err := pkg.NewError(
		"Bad Request",
		pkg.ErrorTypeBadRequest,
		ErrorWithdrawIsNotStartable,
		nil,
	)
	return err
}

func NewErrorWithdrawMaxAttempts() error {
	err := pkg.NewError(
		"Bad Request",
		pkg.ErrorTypeBadRequest,
		ErrorWithdrawMaxAttempts,
		nil,
	)
	return err
}
