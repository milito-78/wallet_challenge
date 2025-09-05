package domains

import (
	"github/spshop/wallet/domains/enums"
	"time"

	"github.com/shopspring/decimal"
)

type WalletTransaction struct {
	ID              int64
	WalletID        int64
	TransactionType enums.TransactionType
	Amount          decimal.Decimal
	Status          enums.TransactionStatus
	ReferenceType   enums.TransactionReferenceType
	ReferenceID     *int64
	TrackingNumber  string
	Description     string
	ReleaseAt       *time.Time
	CreatedAt       time.Time
}

type WalletTransactionsList struct {
	Data []*WalletTransaction
	Paginate
}
