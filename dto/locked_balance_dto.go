package dto

import (
	"time"

	"github.com/milito-78/wallet_challenge/domains/enums"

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
