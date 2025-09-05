package domains

import (
	"github/spshop/wallet/domains/enums"
	"time"

	"github.com/shopspring/decimal"
)

type WalletTransaction struct {
	ID              int64
	WalletID        int64
	ReferenceType   enums.TransactionReferenceType
	TransactionType enums.TransactionType
	Amount          decimal.Decimal
	Status          enums.TransactionStatus
	ReferenceID     *int64
	TrackingNumber  string
	Description     string
	CreatedAt       time.Time
}

type WalletTransactionsList struct {
	Data []*WalletTransaction
	Paginate
}
