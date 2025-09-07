package repositories

import (
	"database/sql"
	"log/slog"

	"github.com/milito-78/wallet_challenge/errors"
	"github.com/milito-78/wallet_challenge/pkg"

	"github.com/go-sql-driver/mysql"
)

func closeRowsQuery(logger *slog.Logger, query *sql.Rows) {
	err := query.Close()
	if err != nil {
		logger.Error("Error during close query!", "err", err)
	}
}

func isUniqueConstraintViolation(err error) bool {
	var mysqlErr *mysql.MySQLError
	if errors.As(err, &mysqlErr) {
		return pkg.ExistsInUint16Array(mysqlErr.Number, []uint16{1062, 1557, 1569, 1586})
	}

	return false
}
