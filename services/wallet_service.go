package services

import (
	"context"
	"time"

	"github.com/milito-78/wallet_challenge/domains"
	"github.com/milito-78/wallet_challenge/domains/enums"
	"github.com/milito-78/wallet_challenge/dto"
	"github.com/milito-78/wallet_challenge/repositories/repository_contracts"

	"github.com/shopspring/decimal"
)

type WalletService struct {
	repo repository_contracts.WalletsRepository
}

func NewWalletService(r repository_contracts.WalletsRepository) *WalletService {
	return &WalletService{repo: r}
}

func (s *WalletService) GetWallet(ctx context.Context, userID int64) (*domains.Wallet, error) {
	wallet, err := s.repo.FindByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}
	return wallet, nil
}

func (s *WalletService) Increase(ctx context.Context, data dto.IncreaseBalanceDTO, releaseAt *time.Time) error {
	if releaseAt != nil {
		return s.LockBalance(ctx, dto.LockedBalanceDTO{
			UserID:         data.UserID,
			Amount:         data.Amount,
			TrackingNumber: data.TrackingNumber,
			Metadata:       data.Metadata,
			ReferenceType:  enums.TransactionReferenceTypeINCREASE,
			ReferenceID:    data.ReferenceID,
			Type:           enums.TransactionTypeINCREASE,
			ReleaseAt:      releaseAt,
		})
	}
	return s.repo.IncreaseBalance(ctx, data)
}

func (s *WalletService) Decrease(ctx context.Context, data dto.DecreaseBalanceDTO) error {
	return s.repo.DecreaseBalance(ctx, data)
}

func (s *WalletService) ListTransactions(ctx context.Context, filter domains.WalletTransactionsFilter) (paginate *domains.WalletTransactionsList) {
	return s.repo.TransactionPaginate(ctx, filter)
}

func (s *WalletService) LockBalance(ctx context.Context, data dto.LockedBalanceDTO) (err error) {
	return s.repo.LockBalance(ctx, data)
}

func (s *WalletService) UnlockBalance(ctx context.Context, userID int64, amount decimal.Decimal, trackingNumber string, description string) (err error) {
	return s.repo.UnlockBalance(ctx, userID, amount, trackingNumber, description)
}

func (s *WalletService) CommitLockedBalance(ctx context.Context, userID int64, amount decimal.Decimal, trackingNumber string, description string) (err error) {
	return s.repo.CommitLockedBalance(ctx, userID, amount, trackingNumber, description)
}
