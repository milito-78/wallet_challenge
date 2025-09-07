package connections

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/milito-78/wallet_challenge/configs"
	"github.com/milito-78/wallet_challenge/pkg"
)

func NewMysqlConnection(ctx context.Context, cfg configs.MysqlConfig) (db *sql.DB, err error) {
	var (
		logger    = pkg.GetLoggerFromContext(ctx).With("scope", "func@NewMysqlConnection")
		cancel    context.CancelFunc
		currentDB string
	)

	logger.Info("Creating dns for database connection")
	dns := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local", cfg.User, cfg.Password, cfg.Host, cfg.Port, cfg.Name)

	logger.DebugContext(ctx, "Open Mysql connection with credentials", "dns", dns)
	db, err = sql.Open("mysql", dns)
	if err != nil {
		logger.Error("Error during connect to database", "error", err)
		return nil, err
	}

	ctx, cancel = context.WithTimeout(ctx, time.Second)
	defer cancel()

	if err = db.PingContext(ctx); err != nil {
		logger.Error("Error during ping mysql!", "error", err)
		return nil, err
	}

	err = db.QueryRowContext(ctx, `SELECT DATABASE()`).Scan(&currentDB)
	if err != nil || currentDB == "" {
		logger.Error("No database selected or error checking database", "error", err)
		return nil, errors.New("no database selected")
	}

	// See "Important settings" section.
	db.SetConnMaxLifetime(cfg.MaxLifeTimeMinute)
	db.SetConnMaxIdleTime(cfg.MaxIdleTimeMinute)
	db.SetMaxOpenConns(cfg.MaxOpenConnectionCount)
	db.SetMaxIdleConns(cfg.MaxIdleConnectionCount)

	logger.Info("Connected to Mysql")

	return db, nil
}

func CloseMysqlConnection(ctx context.Context, client *sql.DB) error {
	logger := pkg.GetLoggerFromContext(ctx).With("scope", "func@CloseMysqlConnection")
	logger.Info("Shutting down Mysql")

	err := client.Close()
	if err != nil {
		logger.Error("Error during access to sqlDB", "error", err)
		return err
	}
	logger.Info("Shutdown successfully Mysql")

	return nil
}
