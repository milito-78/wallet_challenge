package deps

import (
	"database/sql"
	"github/spshop/wallet/configs"
)

type Requirements struct {
	Config          configs.Config
	MysqlConnection *sql.DB
}
