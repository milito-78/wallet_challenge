package migration

import (
	"os/signal"
	"syscall"

	"github.com/milito-78/wallet_challenge/configs"
	"github.com/milito-78/wallet_challenge/infrastructure/connections"
	"github.com/milito-78/wallet_challenge/pkg"

	"github.com/spf13/cobra"
)

var (
	migrateUp   bool
	migrateDown bool
)

var Cmd = &cobra.Command{
	Use:   "migrate",
	Short: "Run database migrations",
	Long: `Run database migrations up or down.
Example:
  migrate --up    # Run all pending migrations
  migrate --down  # Rollback the last migration`,
	Run: func(cmd *cobra.Command, args []string) {
		if !migrateUp && !migrateDown {
			cmd.Println("Error: Please specify either --up or --down")
			return
		}

		if migrateUp && migrateDown {
			cmd.Println("Error: Cannot specify both --up and --down")
			return
		}

		runEnv, _ := cmd.Root().PersistentFlags().GetString("env")
		envFileName := pkg.GetEnvFileName(runEnv)

		// new context with system terminate signals handler
		ctx, cancel := signal.NotifyContext(cmd.Context(), syscall.SIGTERM, syscall.SIGQUIT, syscall.SIGKILL, syscall.SIGINT)
		defer cancel()

		// load app configurations
		cfg := configs.LoadEnvFile(envFileName)

		logger := pkg.NewLogger(cfg.App.ServiceFullName(), cfg.App.GetLevel())
		ctx = pkg.ContextWithLogger(ctx, logger)

		// mysql connection
		db, err := connections.NewMysqlConnection(ctx, cfg.Mysql)
		if err != nil {
			logger.Error("Error connecting to database", "err", err)
			return
		}
		defer connections.CloseMysqlConnection(ctx, db)

		// Run migrations
		if migrateUp {
			logger.Info("Running migrations up...")
			if err := RunMigrations(db, logger); err != nil {
				logger.Error("Error running migrations up", "err", err)
				return
			}
			logger.Info("Migrations up completed successfully")
		}

		if migrateDown {
			logger.Info("Running migrations down...")
			if err := RollbackMigrations(db, logger); err != nil {
				logger.Error("Error running migrations down", "err", err)
				return
			}
			logger.Info("Migrations down completed successfully")
		}
	},
}

func init() {
	Cmd.Flags().BoolVar(&migrateUp, "up", false, "Run all pending migrations")
	Cmd.Flags().BoolVar(&migrateDown, "down", false, "Rollback the last migration")
}
