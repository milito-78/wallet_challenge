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

func (w WalletTransaction) IsUnlockable() bool {
	return w.Status != enums.TransactionStatusPENDING
}

type WalletTransactionsFilter struct {
	WalletID       int64
	TrackingNumber string
	Status         enums.TransactionStatus
	ReferenceType  enums.TransactionReferenceType
	ReferenceID    int64
	From           time.Time
	To             time.Time
	Page           uint64
	PerPage        uint64
	OrderBy        string
	Sort           enums.Sort
}

type WalletTransactionsList struct {
	Data []*WalletTransaction
	Paginate
}
