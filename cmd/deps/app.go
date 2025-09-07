package deps

import (
	"context"
	"github/spshop/wallet/configs"
	"github/spshop/wallet/infrastructure/producer"
	"github/spshop/wallet/repositories"
	_ "github/spshop/wallet/repositories"
	"github/spshop/wallet/services"
	"github/spshop/wallet/use_cases"
)

type App struct {
	//config
	Config configs.Config

	//Infra
	Producer producer.Producer

	//services
	WalletService   *services.WalletService
	WithdrawService *services.WithdrawService

	//UseCases
	WalletUseCase *use_cases.WalletUseCase
}

func New(ctx context.Context, r *Requirements) *App {
	rProducer := producer.NewRabbitmqProducer(r.RabbitMQConn)
	//Resolve repositories
	walletRepo := repositories.NewWalletRepository(r.MysqlConnection)
	withdrawRepo := repositories.NewWithdrawalRepository(r.MysqlConnection)

	//Resolve Service
	walletService := services.NewWalletService(walletRepo)
	withdrawService := services.NewWithdrawService(withdrawRepo)

	return &App{
		Config:          r.Config,
		Producer:        rProducer,
		WithdrawService: withdrawService,
		WalletService:   walletService,
		WalletUseCase:   use_cases.NewWalletUseCase(walletService, withdrawService, rProducer),
	}
}
