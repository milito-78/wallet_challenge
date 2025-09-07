package handlers

import (
	"github/spshop/wallet/cmd/deps"
)

type Handler struct {
	WalletHandler *WalletHandler
}

func NewHandler(app *deps.App) *Handler {
	return &Handler{
		WalletHandler: NewWalletHandler(app.WalletUseCase),
	}
}
