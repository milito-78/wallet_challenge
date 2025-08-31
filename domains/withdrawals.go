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
	TrackingNumber     string
	BankAccount        string
	RefNumber          string
	BankTrackingNumber string
	Metadata           []byte
	CreatedAt          time.Time
	UpdatedAt          time.Time
}
