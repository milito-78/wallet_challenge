package handlers

import (
	"context"
	"encoding/json"

	"github.com/milito-78/wallet_challenge/consumer/handlers/messages"
	"github.com/milito-78/wallet_challenge/pkg"
	"github.com/milito-78/wallet_challenge/use_cases"

	"github.com/shopspring/decimal"
)

type CreditHandler struct {
	walletUseCase *use_cases.WalletUseCase
}

func NewCreditHandler(walletUseCase *use_cases.WalletUseCase) *CreditHandler {
	return &CreditHandler{walletUseCase: walletUseCase}
}

func (o CreditHandler) Handle(ctx context.Context, message []byte) (ack bool, err error) {
	logger := pkg.GetLoggerFromContext(ctx).With("scope", "CreditHandler.Handle")
	var data messages.CreditConsume
	err = json.Unmarshal(message, &data)
	if err != nil {
		logger.Error("failed to unmarshal ", "err", err)
		return true, err
	}

	if err = o.walletUseCase.ConsumeCredit(ctx, data.UserID, decimal.NewFromInt(data.Amount), data.TrackingNumber); err != nil {
		logger.Error("Error during process consume credit", "data", data)
	}

	return true, nil
}
