package deps

import (
	"database/sql"
	"github/spshop/wallet/configs"

	"github.com/wagslane/go-rabbitmq"
)

type Requirements struct {
	Config          configs.Config
	MysqlConnection *sql.DB
	RabbitMQConn    *rabbitmq.Conn
}
