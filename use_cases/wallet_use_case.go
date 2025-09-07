package use_cases

import (
	"context"
	"encoding/json"
	"time"

	"github.com/milito-78/wallet_challenge/consumer/handlers/messages"
	"github.com/milito-78/wallet_challenge/domains"
	"github.com/milito-78/wallet_challenge/domains/enums"
	"github.com/milito-78/wallet_challenge/dto"
	"github.com/milito-78/wallet_challenge/errors"
	"github.com/milito-78/wallet_challenge/infrastructure/gateways"
	"github.com/milito-78/wallet_challenge/infrastructure/producer"
	"github.com/milito-78/wallet_challenge/pkg"
	"github.com/milito-78/wallet_challenge/services"

	"github.com/shopspring/decimal"
)

type WalletUseCase struct {
	walletService   *services.WalletService
	withdrawService *services.WithdrawService
	producer        producer.Producer
	gateway         gateways.Provider
	segmentService  *services.SegmentCounterService
}

func NewWalletUseCase(
	walletService *services.WalletService,
	withdrawService *services.WithdrawService,
	producer producer.Producer,
	gateway gateways.Provider,
	segmentService *services.SegmentCounterService,
) *WalletUseCase {
	return &WalletUseCase{walletService: walletService, withdrawService: withdrawService, producer: producer, gateway: gateway, segmentService: segmentService}
}

func (w WalletUseCase) GetWalletForUser(ctx context.Context, userID int64) (wallet *domains.Wallet, err error) {
	return w.walletService.GetWallet(ctx, userID)
}

func (w WalletUseCase) Credit(ctx context.Context, data dto.IncreaseBalanceDTO, releaseAt *time.Time) (trackingNumber string, err error) {
	if data.TrackingNumber == "" {
		track, err := w.segmentService.GetTrackingNumber(ctx, "transaction")
		if err != nil {
			return "", err
		}
		data.TrackingNumber = track
	}
	if err = w.walletService.Increase(ctx, data, releaseAt); err != nil {
		return "", err
	}

	if releaseAt != nil {
		w.produceCredit(ctx, messages.CreditConsume{
			TrackingNumber: data.TrackingNumber,
			Amount:         data.Amount.IntPart(),
			UserID:         data.UserID,
		}, time.Until(*releaseAt))
	}
	return data.TrackingNumber, nil
}

func (w WalletUseCase) RequestWithdraw(ctx context.Context, withdraw *domains.Withdrawal) (created *domains.Withdrawal, err error) {
	if withdraw.TrackingNumber == "" {
		track, err := w.segmentService.GetTrackingNumber(ctx, "withdraw")
		if err != nil {
			return nil, err
		}
		withdraw.TrackingNumber = track
	}
	withdraw.Status = enums.WithdrawStatusCREATED
	created, err = w.withdrawService.RequestWithdraw(ctx, withdraw)
	if err != nil {
		return nil, err
	}
	if err = w.walletService.LockBalance(ctx, dto.LockedBalanceDTO{
		UserID:         created.UserID,
		Amount:         created.Amount,
		TrackingNumber: withdraw.GetTransactionTrackingNumber(),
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
	logger := pkg.GetLoggerFromContext(ctx).With("scope", "WalletUseCase@ProcessWithdraw", "tracking_number", trackingNumber)
	withdraw, err := w.withdrawService.GetWithdrawByTrackingNumber(ctx, trackingNumber)
	if err != nil {
		return err
	}

	if withdraw, err = w.withdrawService.StartProcessingWithdraw(ctx, withdraw.TrackingNumber, nil); err != nil {
		if !pkg.IsSentinelError(err, errors.ErrorWithdrawMaxAttempts) {
			w.withdrawService.RejectWithdraw(ctx, withdraw.TrackingNumber, nil)
			w.walletService.UnlockBalance(ctx, withdraw.UserID, withdraw.Amount, withdraw.GetTransactionTrackingNumber(), "Max attempts problem!")
			return nil
		}

		if !pkg.IsSentinelError(err, errors.ErrorWithdrawIsNotStartable) {
			w.produceWithdrawLater(ctx, messages.ProcessableWithdraw{TrackingNumber: trackingNumber}, time.Minute*3)
		}
		return nil
	}

	if withdraw.BankTrackingNumber != "" {
		if ref, err := w.gateway.InquiryWithdraw(withdraw.BankTrackingNumber); err != nil {
			//It depends on the error cause, but now I prefer to retry again until max attempts
			w.produceWithdrawLater(ctx, messages.ProcessableWithdraw{TrackingNumber: trackingNumber}, time.Minute*3)
			return err
		} else {
			withdraw.RefNumber = ref.RefNumber
			if err = w.withdrawService.ApproveWithdraw(ctx, trackingNumber, withdraw.RefNumber, withdraw.BankTrackingNumber); err != nil {
				logger.Error("error during approve", "step", "bank_number_exists", "err", err)
				return err
			}

			if err = w.walletService.CommitLockedBalance(ctx, withdraw.UserID, withdraw.Amount, withdraw.GetTransactionTrackingNumber(), "Successfully paid"); err != nil {
				logger.Error("error during commit balance", "step", "bank_number_exists", "err", err)
				return err
			}

			return nil
		}

	}
	req := dto.RequestWithdrawDTO{
		Amount:         withdraw.Amount,
		IdempotentID:   withdraw.TrackingNumber,
		BankAccount:    withdraw.BankAccount,
		TrackingNumber: withdraw.BankTrackingNumber,
	}
	tracking, err := w.gateway.GetWithdrawTrackingNumber(req)
	if err != nil {
		logger.Error("error during generate gateway idempotency", "err", err)
		return err
	}

	withdraw.BankTrackingNumber = tracking
	if err = w.withdrawService.Save(ctx, withdraw); err != nil {
		w.produceWithdrawLater(ctx, messages.ProcessableWithdraw{TrackingNumber: trackingNumber}, time.Minute*3)
		logger.Error("error during save gateway idempotency", "err", err)
		return err
	}
	req.TrackingNumber = tracking
	response, err := w.gateway.Withdraw(req)

	if err != nil {
		//It depends on the error cause, but now I prefer to retry again until max attempts
		w.produceWithdrawLater(ctx, messages.ProcessableWithdraw{TrackingNumber: trackingNumber}, time.Minute*3)
		return err
	}

	if err = w.withdrawService.ApproveWithdraw(ctx, trackingNumber, response.RefNumber, withdraw.BankTrackingNumber); err != nil {
		logger.Error("error during approve", "err", err)
		return err
	}

	if err = w.walletService.CommitLockedBalance(ctx, withdraw.UserID, withdraw.Amount, withdraw.GetTransactionTrackingNumber(), "Successfully paid"); err != nil {
		logger.Error("error during commit balance", "err", err)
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

func (w WalletUseCase) produceWithdrawLater(ctx context.Context, withdraw messages.ProcessableWithdraw, delay time.Duration) {
	logger := pkg.GetLoggerFromContext(ctx).With("scope", "WalletUseCase@produceWithdrawLater", "withdraw", withdraw)
	data, err := json.Marshal(withdraw)
	if err != nil {
		logger.Error("error during json marshal", "err", err)
		return
	}

	if err = w.producer.DelayedProduce(ctx, "wallet_exchange", "withdraws", data, delay); err != nil {
		logger.Error("error during produce message", "err", err)
	}
}
