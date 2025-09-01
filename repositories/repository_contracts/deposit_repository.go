package repository_contracts

import (
	"context"
	"github/spshop/wallet/domains"
)

type DepositRepository interface {
	Create(ctx context.Context, deposit *domains.Deposit) (created *domains.Deposit, err error)
	Save(ctx context.Context, deposit *domains.Deposit) (err error)
	FindByID(ctx context.Context, ID int64) (deposit *domains.Deposit, err error)
	FindByTrackingNumber(ctx context.Context, trackingNumber string) (deposit *domains.Deposit, err error)
	Paginate(ctx context.Context, filter domains.DepositsFilter) (paginate *domains.DepositsList)
}
