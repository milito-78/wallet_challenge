package handlers

import (
	"github/spshop/wallet/cmd/deps"
)

type Handler struct {
	WithdrawHandler *WithdrawHandler
	CreditHandler   *CreditHandler
}

func NewHandler(app *deps.App) *Handler {
	return &Handler{
		WithdrawHandler: NewWithdrawHandler(app.WalletUseCase, app.Producer),
		CreditHandler:   NewCreditHandler(app.WalletUseCase),
	}
}
