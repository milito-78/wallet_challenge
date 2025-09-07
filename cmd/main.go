// @title Wallet Service API
// @version 1.0
// @description API documentation for the Wallet service.
// @BasePath /v1
package main

import (
	"context"

	"github.com/milito-78/wallet_challenge/cmd/migration"
	"github.com/milito-78/wallet_challenge/cmd/queue"
	"github.com/milito-78/wallet_challenge/cmd/server"
	_ "github.com/milito-78/wallet_challenge/docs"
	"github.com/milito-78/wallet_challenge/pkg"

	"github.com/spf13/cobra"
)

var (
	env string
)

func main() {
	Execute(context.Background())
}

var rootCmd = &cobra.Command{
	Use:   "Wallet",
	Short: "Wallet service",
}

func Execute(ctx context.Context) {
	logger := pkg.GetLoggerFromContext(ctx).With("scope", "main@Execute")
	if err := rootCmd.ExecuteContext(ctx); err != nil {
		logger.Error("fatal error", "err", err)
		panic(err)
	}
}

func init() {
	// Here you will define your flags and configuration settings.
	// Cobra supports persistent flags, which, if defined here,
	// will be global for your application.
	rootCmd.PersistentFlags().StringVarP(&env, "env", "e", "", "Environment (local|staging|prod)")

	// Cobra also supports local flags, which will only run
	// when this action is called directly.
	rootCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
	rootCmd.AddCommand(
		server.Cmd,
		migration.Cmd,
		queue.Cmd,
	)
}
