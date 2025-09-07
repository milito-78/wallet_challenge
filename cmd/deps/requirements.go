package deps

import (
	"database/sql"

	"github.com/milito-78/wallet_challenge/configs"

	"github.com/redis/go-redis/v9"
	"github.com/wagslane/go-rabbitmq"
)

type Requirements struct {
	Config          configs.Config
	MysqlConnection *sql.DB
	RabbitMQConn    *rabbitmq.Conn
	RedisConn       *redis.Client
}
