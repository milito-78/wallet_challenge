package errors

import (
	"github.com/milito-78/wallet_challenge/pkg"
)

var ErrorDuplicateTransactionTrackingNumber = New("tracking number is duplicate")
var ErrorNotEnoughAvailableBalance = New("balance isn't enough")
var ErrorNotEnoughLockedBalance = New("locked balance insufficient")
var ErrorTransactionStatusCannotChange = New("transaction status cannot be changed")

func NewErrorDuplicateTransactionTrackingNumber(field string, message string) error {
	err := pkg.NewError(
		"Validation Exception",
		pkg.ErrorTypeValidation,
		ErrorDuplicateTransactionTrackingNumber,
		nil,
	)
	err.AddMetadata(field, message)
	return err
}

func NewErrorNotEnoughAvailableBalance() error {
	err := pkg.NewError(
		"Bad Request",
		pkg.ErrorTypeBadRequest,
		ErrorNotEnoughAvailableBalance,
		nil,
	)
	return err
}

func NewErrorNotEnoughLockedBalance() error {
	err := pkg.NewError(
		"Internal Error",
		pkg.ErrorTypeInternal,
		ErrorNotEnoughLockedBalance,
		nil,
	)
	return err
}

func NewErrorAmountProblem(expectedAmount string, actualAmount string) error {
	err := pkg.NewError(
		"Internal Error",
		pkg.ErrorTypeInternal,
		ErrorNotEnoughLockedBalance,
		nil,
	)
	err.AddMetadata("expected_amount", expectedAmount)
	err.AddMetadata("actual_amount", actualAmount)
	return err
}

func NewErrorTransactionStatusCannotChange(current string, to string) error {
	err := pkg.NewError(
		"Bad Request",
		pkg.ErrorTypeBadRequest,
		ErrorTransactionStatusCannotChange,
		nil,
	)
	err.AddMetadata("current_status", current)
	err.AddMetadata("to_status", to)
	return err
}
