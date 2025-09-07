package domains

import (
	"github/spshop/wallet/domains/enums"
	"time"

	"github.com/shopspring/decimal"
)

type Withdrawal struct {
	ID                 int64
	UserID             int64
	Amount             decimal.Decimal
	Status             enums.WithdrawStatus
	AttemptCount       int64
	BankAccount        string
	TrackingNumber     string
	RefNumber          string
	BankTrackingNumber string
	Metadata           []byte
	SubmittedAt        *time.Time
	CreatedAt          time.Time
	UpdatedAt          time.Time
}

func (w Withdrawal) ReachMaxAttempt() bool {
	return w.AttemptCount > 4
}

func (w Withdrawal) GetTransactionTrackingNumber() string {
	return "WITHDRAW-" + w.TrackingNumber
}

type WithdrawalsFilter struct {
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

type WithdrawalsList struct {
	Data []*Withdrawal
	Paginate
}
