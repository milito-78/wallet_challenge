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
	TrackingNumber string     `query:"tracking_number" `
	Status         string     `query:"status" `
	ReferenceType  string     `query:"reference_type" `
	ReferenceID    int64      `query:"reference_id" `
	From           CustomTime `query:"from" `
	To             CustomTime `query:"to" `
	Page           uint64     `query:"page" `
	PerPage        uint64     `query:"per_page" `
}
