package handlers

import (
	"github.com/milito-78/wallet_challenge/cmd/deps"
)

type Handler struct {
	WalletHandler *WalletHandler
}

func NewHandler(app *deps.App) *Handler {
	return &Handler{
		WalletHandler: NewWalletHandler(app.WalletUseCase),
	}
}
