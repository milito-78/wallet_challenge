package deps

import (
	"context"
	"github/spshop/wallet/configs"
	"github/spshop/wallet/infrastructure/gateways"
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
	Gateway  gateways.Provider

	//services
	WalletService   *services.WalletService
	WithdrawService *services.WithdrawService
	SegmentService  *services.SegmentCounterService

	//UseCases
	WalletUseCase *use_cases.WalletUseCase
}

func New(ctx context.Context, r *Requirements) *App {
	//Infra
	rProducer := producer.NewRabbitmqProducer(r.RabbitMQConn)
	gate := gateways.NewTitan(false)

	//Resolve repositories
	walletRepo := repositories.NewWalletRepository(r.MysqlConnection)
	withdrawRepo := repositories.NewWithdrawalRepository(r.MysqlConnection)

	//Resolve Service
	walletService := services.NewWalletService(walletRepo)
	withdrawService := services.NewWithdrawService(withdrawRepo)
	segmentService := services.NewSegmentCounterService(r.RedisConn)

	return &App{
		Config:          r.Config,
		Producer:        rProducer,
		Gateway:         gate,
		WithdrawService: withdrawService,
		WalletService:   walletService,
		SegmentService:  segmentService,
		WalletUseCase:   use_cases.NewWalletUseCase(walletService, withdrawService, rProducer, gate, segmentService),
	}
}
