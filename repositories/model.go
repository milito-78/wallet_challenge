package repositories

import (
	"database/sql"
	"time"

	"github.com/milito-78/wallet_challenge/domains"
	"github.com/milito-78/wallet_challenge/domains/enums"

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

func (w *TransactionModel) IsUnlockable() bool {
	return w.Status != enums.TransactionStatusPENDING
}

type WithdrawalModel struct {
	Model
	UserID             int64
	AttemptCount       int64
	Amount             decimal.Decimal
	Status             enums.WithdrawStatus
	TrackingNumber     string
	BankAccount        string
	RefNumber          sql.NullString
	BankTrackingNumber sql.NullString
	Metadata           sql.RawBytes
	SubmittedAt        *time.Time
}

func NewWithdrawalModelFromDomain(withdrawal *domains.Withdrawal) *WithdrawalModel {
	model := &WithdrawalModel{
		Model: Model{
			Identifier{ID: withdrawal.ID},
			Dates{CreatedAt: withdrawal.CreatedAt, UpdatedAt: withdrawal.UpdatedAt},
		},
		UserID:         withdrawal.UserID,
		Amount:         withdrawal.Amount,
		Status:         withdrawal.Status,
		TrackingNumber: withdrawal.TrackingNumber,
		BankAccount:    withdrawal.BankAccount,
		Metadata:       withdrawal.Metadata,
		SubmittedAt:    withdrawal.SubmittedAt,
		AttemptCount:   withdrawal.AttemptCount,
	}

	if withdrawal.BankTrackingNumber != "" {
		model.BankTrackingNumber = sql.NullString{
			String: withdrawal.BankTrackingNumber,
			Valid:  true,
		}
	}
	if withdrawal.RefNumber != "" {
		model.BankTrackingNumber = sql.NullString{
			String: withdrawal.RefNumber,
			Valid:  true,
		}
	}

	return model
}

func (w *WithdrawalModel) TableName() string {
	return "withdrawals"
}

func (w *WithdrawalModel) ToDomain() *domains.Withdrawal {
	if w == nil {
		return nil
	}

	return &domains.Withdrawal{
		ID:                 w.ID,
		UserID:             w.UserID,
		Amount:             w.Amount,
		Status:             w.Status,
		TrackingNumber:     w.TrackingNumber,
		BankAccount:        w.BankAccount,
		RefNumber:          w.RefNumber.String,
		BankTrackingNumber: w.BankTrackingNumber.String,
		Metadata:           w.Metadata,
		SubmittedAt:        w.SubmittedAt,
		CreatedAt:          w.CreatedAt,
		UpdatedAt:          w.UpdatedAt,
	}
}
