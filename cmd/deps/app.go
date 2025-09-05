package deps

import (
	"context"
	"github/spshop/wallet/configs"
	"github/spshop/wallet/repositories"
	_ "github/spshop/wallet/repositories"
	"github/spshop/wallet/services"
)

type App struct {
	//config
	Config configs.Config

	//services
	WalletService   *services.WalletService
	WithdrawService *services.WithdrawService
}

func New(ctx context.Context, r *Requirements) *App {
	//Resolve repositories
	walletRepo := repositories.NewWalletRepository(r.MysqlConnection)
	withdrawRepo := repositories.NewWithdrawalRepository(r.MysqlConnection)

	//Resolve Service
	walletService := services.NewWalletService(walletRepo)
	withdrawService := services.NewWithdrawService(withdrawRepo)

	return &App{
		Config:          r.Config,
		WithdrawService: withdrawService,
		WalletService:   walletService,
	}
}
