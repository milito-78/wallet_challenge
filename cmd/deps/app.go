package deps

import (
	"context"

	"github.com/milito-78/wallet_challenge/configs"
	"github.com/milito-78/wallet_challenge/infrastructure/gateways"
	"github.com/milito-78/wallet_challenge/infrastructure/producer"
	"github.com/milito-78/wallet_challenge/repositories"
	"github.com/milito-78/wallet_challenge/services"
	"github.com/milito-78/wallet_challenge/use_cases"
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
