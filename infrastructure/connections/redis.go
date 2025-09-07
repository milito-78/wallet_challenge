package connections

import (
	"context"
	"fmt"
	"github.com/milito-78/wallet_challenge/configs"
	"github.com/milito-78/wallet_challenge/pkg"

	"github.com/redis/go-redis/v9"
)

func NewRedis(ctx context.Context, config configs.RedisConfig) (conn *redis.Client, err error) {

	logger := pkg.GetLoggerFromContext(ctx).With("scope", "func@NewRedis")

	addr := fmt.Sprintf("%s:%s", config.Host, config.Port)
	logger.DebugContext(ctx, "Connecting to Redis", "addr", addr)

	opts := &redis.Options{
		Addr:     addr,
		Password: config.Password,
		DB:       config.DB,
		PoolSize: config.PoolSize,
	}

	conn = redis.NewClient(opts)
	// check connection
	if err = conn.Ping(ctx).Err(); err != nil {
		logger.Error("Error during connect to redis", "error", err)
		return conn, err
	}

	logger.Info("Connected to Redis")
	return conn, nil
}
