package errors

import (
	"github/spshop/wallet/pkg"
)

var ErrorDuplicateWithdrawTrackingNumber = New("tracking number is duplicate")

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
