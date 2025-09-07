package handlers

import (
	"context"
	"encoding/json"
	"github/spshop/wallet/consumer/handlers/messages"
	"github/spshop/wallet/infrastructure/producer"
	"github/spshop/wallet/pkg"
	"github/spshop/wallet/use_cases"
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
