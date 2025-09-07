package use_cases

import (
	"context"
	"encoding/json"
	"github/spshop/wallet/consumer/handlers/messages"
	"github/spshop/wallet/domains"
	"github/spshop/wallet/domains/enums"
	"github/spshop/wallet/dto"
	"github/spshop/wallet/infrastructure/gateways"
	"github/spshop/wallet/infrastructure/producer"
	"github/spshop/wallet/pkg"
	"github/spshop/wallet/services"
	"strconv"
	"time"

	"github.com/shopspring/decimal"
)

type WalletUseCase struct {
	walletService   *services.WalletService
	withdrawService *services.WithdrawService
	producer        producer.Producer
	gateway         gateways.Provider
}

func NewWalletUseCase(
	walletService *services.WalletService,
	withdrawService *services.WithdrawService,
	producer producer.Producer,
	gateway gateways.Provider,
) *WalletUseCase {
	return &WalletUseCase{walletService: walletService, withdrawService: withdrawService, producer: producer, gateway: gateway}
}

func (w WalletUseCase) GetWalletForUser(ctx context.Context, userID int64) (wallet *domains.Wallet, err error) {
	return w.walletService.GetWallet(ctx, userID)
}

func (w WalletUseCase) Credit(ctx context.Context, data dto.IncreaseBalanceDTO, releaseAt *time.Time) (trackingNumber string, err error) {
	if data.TrackingNumber == "" {
		//TODO segment handle
		data.TrackingNumber = strconv.Itoa(time.Now().Nanosecond())
	}
	if err = w.walletService.Increase(ctx, data, releaseAt); err != nil {
		return "", err
	}

	if releaseAt != nil {
		w.produceCredit(ctx, messages.CreditConsume{
			TrackingNumber: data.TrackingNumber,
		}, releaseAt.Sub(time.Now()))
	}
	return data.TrackingNumber, nil
}

func (w WalletUseCase) RequestWithdraw(ctx context.Context, withdraw *domains.Withdrawal) (created *domains.Withdrawal, err error) {
	if withdraw.TrackingNumber == "" {
		//TODO segment handle
		withdraw.TrackingNumber = strconv.Itoa(time.Now().Nanosecond())
	}
	withdraw.Status = enums.WithdrawStatusCREATED
	created, err = w.withdrawService.RequestWithdraw(ctx, withdraw)
	if err != nil {
		return nil, err
	}
	if err = w.walletService.LockBalance(ctx, dto.LockedBalanceDTO{
		UserID:         created.UserID,
		Amount:         created.Amount,
		TrackingNumber: "WITHDRAW-" + withdraw.TrackingNumber,
		ReferenceType:  enums.TransactionReferenceTypeWITHDRAW,
		ReferenceID:    &created.ID,
		Type:           enums.TransactionTypeDECREASE,
	}); err != nil {
		withdraw.Status = enums.WithdrawStatusFAILED
		_ = w.withdrawService.Save(ctx, withdraw)
		return nil, err
	}

	w.produceWithdraw(ctx, messages.ProcessableWithdraw{TrackingNumber: withdraw.TrackingNumber})
	return withdraw, nil
}

func (w WalletUseCase) TransactionsList(ctx context.Context, filter domains.WalletTransactionsFilter) (paginate *domains.WalletTransactionsList) {
	if filter.PerPage == 0 {
		filter.PerPage = 15
	}
	if filter.Page == 0 {
		filter.Page = 1
	}
	return w.walletService.ListTransactions(ctx, filter)
}

func (w WalletUseCase) ProcessWithdraw(ctx context.Context, trackingNumber string) (err error) {
	withdraw, err := w.withdrawService.GetWithdrawByTrackingNumber(ctx, trackingNumber)
	if err != nil {
		return err
	}
	req := dto.RequestWithdrawDTO{
		Amount:       withdraw.Amount,
		IdempotentID: withdraw.TrackingNumber,
		BankAccount:  withdraw.BankAccount,
	}
	tracking, err := w.gateway.GetWithdrawTrackingNumber(req)
	if err != nil {
		return err
	}

	withdraw.BankTrackingNumber = tracking
	req.TrackingNumber = tracking

	if err = w.withdrawService.ApproveWithdraw(ctx, trackingNumber, withdraw.RefNumber, withdraw.BankTrackingNumber); err != nil {
		return err
	}

	if err = w.walletService.CommitLockedBalance(ctx, withdraw.UserID, withdraw.Amount, "WITHDRAW-"+withdraw.TrackingNumber, "Successfully paid"); err != nil {
		return err
	}

	return nil
}

func (w WalletUseCase) ConsumeCredit(ctx context.Context, userID int64, amount decimal.Decimal, trackingNumber string) error {
	err := w.walletService.CommitLockedBalance(ctx, userID, amount, trackingNumber, "Successful Consume")
	if err != nil {
		return err
	}
	return nil
}

func (w WalletUseCase) produceCredit(ctx context.Context, credit messages.CreditConsume, delay time.Duration) {
	logger := pkg.GetLoggerFromContext(ctx).With("scope", "WalletUseCase@produceCredit", "credit", credit, "delay", delay)
	data, err := json.Marshal(credit)
	if err != nil {
		logger.Error("error during json marshal", "err", err)
		return
	}

	if err = w.producer.DelayedProduce(ctx, "wallet_exchange", "credit_consume", data, delay); err != nil {
		logger.Error("error during produce message", "err", err)
	}
}

func (w WalletUseCase) produceWithdraw(ctx context.Context, withdraw messages.ProcessableWithdraw) {
	logger := pkg.GetLoggerFromContext(ctx).With("scope", "WalletUseCase@produceWithdraw", "withdraw", withdraw)
	data, err := json.Marshal(withdraw)
	if err != nil {
		logger.Error("error during json marshal", "err", err)
		return
	}

	if err = w.producer.Produce(ctx, "wallet_exchange", "withdraws", data); err != nil {
		logger.Error("error during produce message", "err", err)
	}
}

//TODO
// error handling
// swagger
// redo payment
