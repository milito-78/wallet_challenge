package handlers

import (
	"context"
	"encoding/json"

	"github.com/milito-78/wallet_challenge/consumer/handlers/messages"
	"github.com/milito-78/wallet_challenge/infrastructure/producer"
	"github.com/milito-78/wallet_challenge/pkg"
	"github.com/milito-78/wallet_challenge/use_cases"
)

type WithdrawHandler struct {
	walletUseCase *use_cases.WalletUseCase
	producer      producer.Producer
}

func NewWithdrawHandler(walletUseCase *use_cases.WalletUseCase, producer producer.Producer) *WithdrawHandler {
	return &WithdrawHandler{walletUseCase: walletUseCase, producer: producer}
}

func (o WithdrawHandler) Handle(ctx context.Context, message []byte) (ack bool, err error) {
	logger := pkg.GetLoggerFromContext(ctx).With("scope", "WithdrawHandler.Handle")
	var data messages.ProcessableWithdraw
	err = json.Unmarshal(message, &data)
	if err != nil {
		logger.Error("failed to unmarshal ", "err", err)
		return true, err
	}

	if err = o.walletUseCase.ProcessWithdraw(ctx, data.TrackingNumber); err != nil {
		logger.Error("Error during process withdraw", "tracking_number", data.TrackingNumber)
	}

	return true, nil
}
