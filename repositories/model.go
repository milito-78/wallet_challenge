package repositories

import (
	"github/spshop/wallet/domains"
	"github/spshop/wallet/domains/enums"
	"time"

	"github.com/shopspring/decimal"
)

type (
	Identifier struct {
		ID int64
	}
	Dates struct {
		CreatedAt time.Time
		UpdatedAt time.Time
	}
	SoftDelete struct {
		DeletedAt *time.Time
	}
	Model struct {
		Identifier
		Dates
	}
)

type WalletModel struct {
	Model
	UserID           int64
	AvailableBalance decimal.Decimal
	LockedBalance    decimal.Decimal
}

func (w *WalletModel) TableName() string {
	return "wallets"
}

func (w *WalletModel) ToDomain() *domains.Wallet {
	if w == nil {
		return nil
	}

	return &domains.Wallet{
		ID:               w.ID,
		UserID:           w.UserID,
		AvailableBalance: w.AvailableBalance,
		LockedBalance:    w.LockedBalance,
		CreatedAt:        w.CreatedAt,
		UpdatedAt:        w.UpdatedAt,
	}
}

type TransactionModel struct {
	Identifier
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

func (w *TransactionModel) TableName() string {
	return "wallet_transactions"
}

func (w *TransactionModel) ToDomain() *domains.WalletTransaction {
	if w == nil {
		return nil
	}

	return &domains.WalletTransaction{
		ID:              w.ID,
		WalletID:        w.WalletID,
		TransactionType: w.TransactionType,
		Amount:          w.Amount,
		Status:          w.Status,
		ReferenceType:   w.ReferenceType,
		ReferenceID:     w.ReferenceID,
		TrackingNumber:  w.TrackingNumber,
		Description:     w.Description,
		ReleaseAt:       w.ReleaseAt,
		CreatedAt:       w.CreatedAt,
	}
}
