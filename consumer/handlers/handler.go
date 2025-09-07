package handlers

import (
	"github.com/milito-78/wallet_challenge/cmd/deps"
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
