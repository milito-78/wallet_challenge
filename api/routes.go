package api

import (
	echoSwagger "github.com/swaggo/echo-swagger"
)

func (r *Router) httpRoutes() {

	r.echo.GET("health", r.handler.Health)
	r.echo.GET("metrics", r.handler.Metrics())
	r.echo.GET("/swagger/*", echoSwagger.WrapHandler)

	v1 := r.echo.Group("/v1")
	{
		wallet := v1.Group("/wallet")
		{
			wallet.GET("/:uid", r.handler.WalletHandler.GetBalance)
			wallet.GET("/:uid/transactions", r.handler.WalletHandler.Transactions)
			wallet.POST("/:uid/credit", r.handler.WalletHandler.Credit)
			wallet.POST("/:uid/withdraw", r.handler.WalletHandler.Withdraw)
		}
	}
}
