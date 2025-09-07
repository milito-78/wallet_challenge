package queue

import (
	"fmt"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/milito-78/wallet_challenge/cmd/deps"
	"github.com/milito-78/wallet_challenge/configs"
	"github.com/milito-78/wallet_challenge/consumer"
	"github.com/milito-78/wallet_challenge/consumer/handlers"
	"github.com/milito-78/wallet_challenge/infrastructure/connections"
	"github.com/milito-78/wallet_challenge/pkg"

	"github.com/getsentry/sentry-go"
	"github.com/spf13/cobra"
)

type consumers struct {
	Queue consumer.QueueName
	Group consumer.ExchangeName
}

func init() {
	// Define flags
	Cmd.Flags().StringSliceVarP(&queueAndGroupsFlag, "queue-group", "q", []string{}, "<queue:group> should be name of queue and consumer group name")
}

var (
	queueAndGroupsFlag []string
	queueAndGroups     []consumers
	Cmd                = &cobra.Command{
		Use:       "consumer",
		Short:     "Inputs listen from rabbitmq",
		ValidArgs: make([]cobra.Completion, 0),
		RunE: func(cmd *cobra.Command, args []string) error {
			runEnv, _ := cmd.Root().PersistentFlags().GetString("env")
			envFileName := pkg.GetEnvFileName(runEnv)

			cmd.Printf("Starting Server application in %s ... \n", runEnv)

			if len(queueAndGroupsFlag) == 0 {
				return fmt.Errorf("invalid flags! flags must be filled at least with one queue:group")
			}
			queueAndGroups = make([]consumers, 0, len(queueAndGroups))
			for _, q := range queueAndGroupsFlag {
				contains := strings.Split(q, ":")
				if len(contains) <= 1 {
					return fmt.Errorf("format of queue:group should be like this queue-name:group-name")
				}

				queueAndGroups = append(queueAndGroups, consumers{
					Queue: consumer.QueueName(contains[0]),
					Group: consumer.ExchangeName(contains[1]),
				})
			}

			ctx := cmd.Context()
			// new context with system terminate signals handler
			ctx, cancel := signal.NotifyContext(ctx, syscall.SIGTERM, syscall.SIGQUIT, syscall.SIGKILL, syscall.SIGINT)
			defer cancel()

			requirements := &deps.Requirements{}

			// load app configurations
			cfg := configs.LoadEnvFile(envFileName)

			requirements.Config = cfg

			logger := pkg.NewLogger(cfg.App.Name, cfg.App.GetLevel())
			ctx = pkg.ContextWithLogger(ctx, logger)

			// sentry
			pkg.InitSentry(ctx, cfg)
			defer sentry.Flush(2 * time.Second)

			// mysql connection
			db, err := connections.NewMysqlConnection(ctx, cfg.Mysql)
			if err != nil {
				panic(err)
			}
			requirements.MysqlConnection = db

			redClient, err := connections.NewRedis(ctx, requirements.Config.Redis)
			if err != nil {
				logger.Error("Error connecting to redis and goes to panic", "error", err)
				panic(err)
			}
			requirements.RedisConn = redClient

			//Resolve app
			app := deps.New(ctx, requirements)
			handler := handlers.NewHandler(app)
			engine := consumer.NewEngine(cfg, handler)

			engine.InitHandlers()
			for _, group := range queueAndGroups {
				logger.Info("Now prepare these groups to run : ", "queue", group.Queue, "group", group.Group)
				engine.PrepareConsumer(ctx, group.Queue, group.Group)
			}
			logger.Info(fmt.Sprintf("%d numbers of consumer prepared", len(queueAndGroups)))
			go engine.Run(ctx)

			// wait for shutdown signal
			<-ctx.Done()

			err = connections.CloseMysqlConnection(ctx, db)
			if err != nil {
				logger.Error("error during close mysql", "err", err)
				return err
			}

			return nil
		},
	}
)
