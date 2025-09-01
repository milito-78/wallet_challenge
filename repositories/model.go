package repositories

import (
	"database/sql"
	"github/spshop/wallet/errors"
	"github/spshop/wallet/pkg"
	"log/slog"
	"time"

	"github.com/go-sql-driver/mysql"
)

type (
	Identifier struct {
		ID int64
	}
	Dates struct {
		CreatedAt time.Time
		UpdatedAt time.Time
	}
	SoftDelete struct {
		DeletedAt *time.Time
	}
	Model struct {
		Identifier
		Dates
	}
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
