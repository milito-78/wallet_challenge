package deps

import (
	"context"
	"github/spshop/wallet/configs"
	_ "github/spshop/wallet/repositories"
)

type App struct {
	//config
	Config configs.Config

	//services

}

func New(ctx context.Context, r *Requirements) *App {
	//Resolve repositories

	//Resolve Service

	return &App{
		Config: r.Config,
	}
}
