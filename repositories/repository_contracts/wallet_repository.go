package repository_contracts

import (
	"context"

	"github.com/milito-78/wallet_challenge/domains"
	"github.com/milito-78/wallet_challenge/dto"

	"github.com/shopspring/decimal"
)

type WalletsRepository interface {
	FindByUserID(ctx context.Context, userID int64) (wallet *domains.Wallet, err error)
	IncreaseBalance(ctx context.Context, data dto.IncreaseBalanceDTO) (err error)
	DecreaseBalance(ctx context.Context, data dto.DecreaseBalanceDTO) (err error)
	LockBalance(ctx context.Context, data dto.LockedBalanceDTO) (err error)
	UnlockBalance(ctx context.Context, userID int64, amount decimal.Decimal, trackingNumber string, description string) (err error)
	CommitLockedBalance(ctx context.Context, userID int64, amount decimal.Decimal, trackingNumber string, description string) (err error)
	TransactionPaginate(ctx context.Context, filter domains.WalletTransactionsFilter) (paginate *domains.WalletTransactionsList)
}
