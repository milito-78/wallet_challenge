package domains

import (
	"time"

	"github.com/shopspring/decimal"
)

type Wallet struct {
	ID               int64
	UserID           int64
	AvailableBalance decimal.Decimal
	LockedBalance    decimal.Decimal
	CreatedAt        time.Time
	UpdatedAt        time.Time
}

func (w *Wallet) TotalBalance() decimal.Decimal {
	return w.AvailableBalance.Add(w.LockedBalance)
}
