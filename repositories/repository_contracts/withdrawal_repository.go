package repository_contracts

import (
	"context"

	"github.com/milito-78/wallet_challenge/domains"
)

type WithdrawalsRepository interface {
	Create(ctx context.Context, withdraw *domains.Withdrawal) (created *domains.Withdrawal, err error)
	Save(ctx context.Context, withdraw *domains.Withdrawal) (err error)
	FindByID(ctx context.Context, ID int64) (withdraw *domains.Withdrawal, err error)
	FindByTrackingNumber(ctx context.Context, trackingNumber string) (withdraw *domains.Withdrawal, err error)
	Paginate(ctx context.Context, filter domains.WithdrawalsFilter) (paginate *domains.WithdrawalsList)
}
