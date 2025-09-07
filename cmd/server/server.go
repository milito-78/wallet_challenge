package server

import (
	"context"
	"os/signal"
	"syscall"
	"time"

	"github.com/milito-78/wallet_challenge/api"
	"github.com/milito-78/wallet_challenge/api/handlers"
	"github.com/milito-78/wallet_challenge/cmd/deps"
	"github.com/milito-78/wallet_challenge/configs"
	"github.com/milito-78/wallet_challenge/infrastructure/connections"
	"github.com/milito-78/wallet_challenge/pkg"

	"github.com/getsentry/sentry-go"
	"github.com/spf13/cobra"
)

var Cmd = &cobra.Command{
	Use:   "http-server",
	Short: "Start the http server",
	Run: func(cmd *cobra.Command, args []string) {
		runEnv, _ := cmd.Root().PersistentFlags().GetString("env")
		envFileName := pkg.GetEnvFileName(runEnv)

		cmd.Printf("Starting Server application in %s ... \n", runEnv)

		// new context with system terminate signals handler
		ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGQUIT, syscall.SIGKILL, syscall.SIGINT)
		defer cancel()

		requirements := &deps.Requirements{}

		// load app configurations
		cfg := configs.LoadEnvFile(envFileName)

		requirements.Config = cfg

		logger := pkg.NewLogger(cfg.App.ServiceFullName(), cfg.App.GetLevel())
		// add logger to context. It will be used in other packages that need logger
		ctx = pkg.ContextWithLogger(ctx, logger)

		// sentry
		pkg.InitSentry(ctx, requirements.Config)
		defer sentry.Flush(2 * time.Second)

		// mysql connection
		db, err := connections.NewMysqlConnection(ctx, requirements.Config.Mysql)
		if err != nil {
			logger.Error("Error connecting to database and goes to panic", "error", err)
			panic(err)
		}
		requirements.MysqlConnection = db
		redClient, err := connections.NewRedis(ctx, requirements.Config.Redis)
		if err != nil {
			logger.Error("Error connecting to redis and goes to panic", "error", err)
			panic(err)
		}
		requirements.RedisConn = redClient

		rConn, err := connections.NewRabbitMQConnection(ctx, requirements.Config.Rabbitmq)
		if err != nil {
			logger.Error("Error connecting to rabbitmq and goes to panic", "error", err)
			panic(err)
		}
		requirements.RabbitMQConn = rConn
		//Resolve app
		app := deps.New(ctx, requirements)

		// Resolve handlers
		handler := handlers.NewHandler(app)

		// New Router
		logger.Info("Initializing router...")
		router := api.NewRouter(ctx, requirements.Config, handler)
		logger.Info("Router initialized successfully...")

		go router.Serve(ctx)

		// wait for shutdown signal
		<-ctx.Done()

		// shutdown the server
		logger.Info("Shutting down the router...")
		if err := router.ShutDown(ctx); err != nil {
			logger.Error("Failed to shutdown router", "error", err)
		}
		logger.Info("Router shutdown successfully")

		// shutdown the mysql connection
		logger.Info("Shutting down mysql connection...")
		if err := connections.CloseMysqlConnection(ctx, db); err != nil {
			logger.Error("Failed to shutdown database connection", "error", err)
		}
		logger.Info("Mysql connection shutdown successfully")

	},
}
