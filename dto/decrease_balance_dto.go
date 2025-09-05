package dto

import (
	"github.com/shopspring/decimal"
)

type DecreaseBalanceDTO struct {
	UserID         int64
	Amount         decimal.Decimal
	TrackingNumber string
	Metadata       []byte
	ReferenceID    *int64
}
