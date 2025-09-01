package domains

import (
	"github/spshop/wallet/domains/enums"
	"time"

	"github.com/shopspring/decimal"
)

type Deposit struct {
	ID             int64
	UserID         int64
	Amount         decimal.Decimal
	Status         enums.DepositStatus
	TrackingNumber string
	BankAccount    string
	RefNumber      string
	Metadata       []byte
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

type DepositsFilter struct {
	UserID         int64
	TrackingNumber string
	Status         enums.WithdrawStatus
	BankAccount    string
	From           string
	To             string
	Page           uint64
	PerPage        uint64
	OrderBy        string
	Sort           enums.Sort
}

type DepositsList struct {
	Data []*Deposit
	Paginate
}
