package requests

import (
	"github.com/shopspring/decimal"
)

type CreditRequest struct {
	Amount         int64      `json:"amount" validate:"required,gt=0"`
	ReleaseAt      CustomTime `json:"release_at"`
	TrackingNumber string     `json:"tracking_number"`
}

func (c CreditRequest) GetAmount() decimal.Decimal {
	return decimal.NewFromInt(c.Amount)
}

type WithdrawRequest struct {
	Amount         int64  `json:"amount" validate:"required,gt=0"`
	BankAccount    string `json:"bank_account" validate:"required"`
	TrackingNumber string `json:"tracking_number"`
}

func (c WithdrawRequest) GetAmount() decimal.Decimal {
	return decimal.NewFromInt(c.Amount)
}

type TransactionFilter struct {
	TrackingNumber string     `json:"tracking_number,omitempty"`
	Status         string     `json:"status,omitempty"`
	ReferenceType  string     `json:"reference_type,omitempty"`
	ReferenceID    int64      `json:"reference_id,omitempty"`
	From           CustomTime `json:"from,omitempty"`
	To             CustomTime `json:"to,omitempty"`
	Page           uint64     `json:"page,omitempty"`
	PerPage        uint64     `json:"per_page,omitempty"`
}
