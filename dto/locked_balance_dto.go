package dto

import (
	"github/spshop/wallet/domains/enums"
	"time"

	"github.com/shopspring/decimal"
)

type LockedBalanceDTO struct {
	UserID         int64
	Amount         decimal.Decimal
	TrackingNumber string
	Metadata       []byte
	ReferenceType  enums.TransactionReferenceType
	ReferenceID    *int64
	Type           enums.TransactionType
	ReleaseAt      *time.Time
}
