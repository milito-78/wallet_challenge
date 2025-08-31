package repositories

import (
	"database/sql"
	"log/slog"
	"time"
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
