package dto

import (
	"github.com/shopspring/decimal"
)

type RequestWithdrawDTO struct {
	Amount         decimal.Decimal
	IdempotentID   string
	BankAccount    string
	TrackingNumber string
	Metadata       []byte
}

type WithdrawResponseDTO struct {
	Amount         decimal.Decimal
	BankAccount    string
	TrackingNumber string
	RefNumber      string
	Metadata       []byte
}
