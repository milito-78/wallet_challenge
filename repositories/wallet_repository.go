package repositories

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/milito-78/wallet_challenge/dto"
	"github.com/milito-78/wallet_challenge/pkg"
	"github.com/milito-78/wallet_challenge/repositories/repository_contracts"

	"github.com/milito-78/wallet_challenge/domains"
	"github.com/milito-78/wallet_challenge/domains/enums"
	"github.com/milito-78/wallet_challenge/errors"

	"github.com/Masterminds/squirrel"
	"github.com/getsentry/sentry-go"
	"github.com/shopspring/decimal"
)

type WalletRepository struct {
	db *sql.DB
}

func NewWalletRepository(db *sql.DB) repository_contracts.WalletsRepository {
	return &WalletRepository{db: db}
}

func (w *WalletRepository) findWalletForUser(ctx context.Context, runner squirrel.BaseRunner, userID int64) (wallet *WalletModel, err error) {
	var (
		logger       = pkg.GetLoggerFromContext(ctx).With("scope", "WalletRepository@findWalletForUser", "user_id", userID)
		find         = &WalletModel{}
		row          squirrel.RowScanner
		result       sql.Result
		lastInsertID int64
	)

	row = squirrel.
		Select(
			"id",
			"user_id",
			"available_balance",
			"locked_balance",
			"created_at",
			"updated_at",
		).
		From(find.TableName()).
		Where("user_id = ?", userID).
		RunWith(runner).
		QueryRowContext(ctx)

	if err = row.Scan(
		&find.ID,
		&find.UserID,
		&find.AvailableBalance,
		&find.LockedBalance,
		&find.CreatedAt,
		&find.UpdatedAt,
	); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			result, err = squirrel.
				Insert(find.TableName()).
				Columns(
					"user_id",
					"available_balance",
					"locked_balance",
				).
				Values(userID, 0, 0).
				RunWith(runner).
				ExecContext(ctx)
			if err != nil {
				if isUniqueConstraintViolation(err) {
					logger.Error("mysql [DUPLICATE] error during insert wallet:", "err", err)
					return nil, errors.NewInternalError(err)
				}
				logger.Error("Error during insert wallet", "err", err)
				sentry.CaptureException(fmt.Errorf("failed to insert wallet: {user_id: %d, error %v}", userID, err))

				return nil, errors.NewInternalError(err)
			}

			lastInsertID, err = result.LastInsertId()
			if err != nil {
				logger.Error("Error during get last insert id wallet", "err", err)
				return nil, errors.NewInternalError(err)
			}
			find.ID = lastInsertID
			find.UserID = userID
			find.AvailableBalance = decimal.Zero
			find.LockedBalance = decimal.Zero
			find.CreatedAt = time.Now()
			find.UpdatedAt = time.Now()
			return find, nil
		}
		logger.Error("error during get wallet", "err", err)
		return nil, errors.NewInternalError(err)
	}

	return find, nil

}

func (w *WalletRepository) findTransactionByTrackingNumber(ctx context.Context, runner squirrel.BaseRunner, walletID int64, trackingNumber string) (find *TransactionModel, err error) {
	var (
		logger = pkg.GetLoggerFromContext(ctx).With("scope", "WalletRepository@findTransactionByTrackingNumber", "wallet", walletID)
		rows   *sql.Rows
	)
	find = &TransactionModel{}

	rows, err = squirrel.
		Select(
			"id",
			"wallet_id",
			"transaction_type",
			"reference_type",
			"reference_id",
			"amount",
			"status",
			"tracking_number",
			"description",
			"release_at",
			"created_at",
		).
		From(find.TableName()).
		Where("wallet_id = ?", walletID).
		Where("tracking_number = ?", trackingNumber).
		RunWith(runner).
		QueryContext(ctx)

	if err != nil {
		logger.Error("Error during get withdraw", "err", err)
		return nil, errors.NewInternalError(err)
	}
	defer closeRowsQuery(logger, rows)
	if !rows.Next() {
		// No rows found
		return nil, errors.NewDataNotFoundError()
	}

	if err = rows.Scan(
		&find.ID,
		&find.WalletID,
		&find.TransactionType,
		&find.ReferenceType,
		&find.ReferenceID,
		&find.Amount,
		&find.Status,
		&find.TrackingNumber,
		&find.Description,
		&find.ReleaseAt,
		&find.CreatedAt,
	); err != nil {
		logger.Error("error during get transaction", "err", err)
		sentry.CaptureException(err)
		return nil, errors.NewInternalError(err)
	}

	return find, nil
}

func (w *WalletRepository) updateWalletBalances(ctx context.Context, runner squirrel.BaseRunner, wallet *domains.Wallet) (err error) {
	var (
		logger = pkg.GetLoggerFromContext(ctx).With("scope", "WalletRepository@updateWalletBalances", "wallet", wallet)
		row    sql.Result
		rows   int64
	)

	row, err = squirrel.
		Update((&WalletModel{}).TableName()).
		Set("available_balance", wallet.AvailableBalance).
		Set("locked_balance", wallet.LockedBalance).
		Where("id = ?", wallet.ID).
		RunWith(runner).
		ExecContext(ctx)

	if err != nil {
		sentry.CaptureException(err)
		logger.Error("error during update wallet balance", "err", err)
		return errors.NewInternalError(err)
	}

	if rows, err = row.RowsAffected(); err != nil {
		return errors.NewInternalError(err)
	} else if rows <= 0 {
		return errors.NewInternalError(fmt.Errorf("no rows affected"))
	}

	return err
}

func (w *WalletRepository) insertTransaction(ctx context.Context, runner squirrel.BaseRunner, transaction *domains.WalletTransaction) (err error) {
	var (
		logger = pkg.GetLoggerFromContext(ctx).With("scope", "WalletRepository@insertTransaction", "transaction", transaction)
		tr     = TransactionModel{}
	)
	_, err = squirrel.
		Insert(tr.TableName()).
		Columns("wallet_id", "transaction_type", "reference_type", "reference_id", "amount", "status", "tracking_number", "description", "release_at").
		Values(
			transaction.WalletID,
			int32(transaction.TransactionType),
			transaction.ReferenceType,
			transaction.ReferenceID,
			transaction.Amount,
			transaction.Status,
			transaction.TrackingNumber,
			transaction.Description,
			transaction.ReleaseAt,
		).
		RunWith(runner).
		ExecContext(ctx)

	if err != nil {
		if isUniqueConstraintViolation(err) {
			return errors.NewErrorDuplicateTransactionTrackingNumber("tracking_number", "The tracking_number exists")
		}
		sentry.CaptureException(err)
		logger.Error("error during insert transaction", "err", err)
		return errors.NewInternalError(err)
	}

	return nil
}

func (w *WalletRepository) changeTransactionStatus(ctx context.Context, runner squirrel.BaseRunner, ID int64, status enums.TransactionStatus, description string) (err error) {
	_, err = squirrel.
		Update((&TransactionModel{}).TableName()).
		Set("status", status).
		Set("description", description).
		Where("id = ?", ID).
		RunWith(runner).
		ExecContext(ctx)
	return err
}

func (w *WalletRepository) FindByUserID(ctx context.Context, userID int64) (wallet *domains.Wallet, err error) {
	var find *WalletModel
	find, err = w.findWalletForUser(ctx, w.db, userID)
	if err != nil {
		return nil, err
	}
	return find.ToDomain(), nil
}

func (w *WalletRepository) IncreaseBalance(ctx context.Context, data dto.IncreaseBalanceDTO) (err error) {
	var (
		logger = pkg.GetLoggerFromContext(ctx).With("scope", "WalletRepository@IncreaseBalance", "data", data)
		tx     *sql.Tx
		wallet *WalletModel
	)

	tx, err = w.db.BeginTx(ctx, &sql.TxOptions{})
	if err != nil {
		logger.Error("error during start transaction", "err", err)
		return errors.NewInternalError(err)
	}
	defer func() {
		if err != nil {
			tx.Rollback()
		}
	}()

	wallet, err = w.findWalletForUser(ctx, tx, data.UserID)
	if err != nil {
		return err
	}

	if err = w.insertTransaction(
		ctx,
		tx,
		&domains.WalletTransaction{
			WalletID:        wallet.ID,
			ReferenceType:   enums.TransactionReferenceTypeINCREASE,
			TransactionType: enums.TransactionTypeINCREASE,
			Amount:          data.Amount,
			Status:          enums.TransactionStatusSUCCESS,
			TrackingNumber:  data.TrackingNumber,
		},
	); err != nil {
		return err
	}

	wallet.AvailableBalance = wallet.AvailableBalance.Add(data.Amount)
	if err = w.updateWalletBalances(ctx, tx, wallet.ToDomain()); err != nil {
		return err
	}

	return tx.Commit()
}

func (w *WalletRepository) DecreaseBalance(ctx context.Context, data dto.DecreaseBalanceDTO) (err error) {
	var (
		logger = pkg.GetLoggerFromContext(ctx).With("scope", "WalletRepository@DecreaseBalance", "data", data)
		tx     *sql.Tx
		wallet *WalletModel
	)

	tx, err = w.db.BeginTx(ctx, nil)
	if err != nil {
		logger.Error("error during start transaction", "err", err)
		return errors.NewInternalError(err)
	}
	defer func() {
		if err != nil {
			tx.Rollback()
		}
	}()

	wallet, err = w.findWalletForUser(ctx, tx, data.UserID)
	if err != nil {
		return err
	}

	if wallet.AvailableBalance.LessThan(data.Amount) {
		return errors.NewErrorNotEnoughAvailableBalance()
	}

	if err = w.insertTransaction(
		ctx,
		tx,
		&domains.WalletTransaction{
			WalletID:        wallet.ID,
			ReferenceType:   enums.TransactionReferenceTypeDECREASE,
			TransactionType: enums.TransactionTypeDECREASE,
			Amount:          data.Amount,
			Status:          enums.TransactionStatusSUCCESS,
			TrackingNumber:  data.TrackingNumber,
		},
	); err != nil {
		return err
	}

	wallet.AvailableBalance = wallet.AvailableBalance.Sub(data.Amount)
	if err = w.updateWalletBalances(ctx, tx, wallet.ToDomain()); err != nil {
		return err
	}

	return tx.Commit()
}

func (w *WalletRepository) LockBalance(ctx context.Context, data dto.LockedBalanceDTO) (err error) {
	var (
		logger = pkg.GetLoggerFromContext(ctx).With("scope", "WalletRepository@LockBalance", "data", data)
		tx     *sql.Tx
		wallet *WalletModel
	)

	tx, err = w.db.BeginTx(ctx, nil)
	if err != nil {
		logger.Error("error during start transaction", "err", err)
		return errors.NewInternalError(err)
	}

	defer func() {
		if err != nil {
			tx.Rollback()
		}
	}()

	wallet, err = w.findWalletForUser(ctx, tx, data.UserID)
	if err != nil {
		return err
	}

	transactionType := enums.TransactionTypeDECREASE
	if data.ReferenceType == enums.TransactionReferenceTypeINCREASE {
		transactionType = enums.TransactionTypeINCREASE
	}

	if transactionType != enums.TransactionTypeINCREASE && wallet.AvailableBalance.LessThan(data.Amount) {
		return errors.NewErrorNotEnoughAvailableBalance()
	}

	if err = w.insertTransaction(
		ctx,
		tx,
		&domains.WalletTransaction{
			WalletID:        wallet.ID,
			ReferenceType:   data.ReferenceType,
			TransactionType: transactionType,
			Amount:          data.Amount,
			Status:          enums.TransactionStatusPENDING,
			ReferenceID:     data.ReferenceID,
			TrackingNumber:  data.TrackingNumber,
			ReleaseAt:       data.ReleaseAt,
		},
	); err != nil {
		return err
	}

	if data.ReferenceType != enums.TransactionReferenceTypeINCREASE {
		wallet.AvailableBalance = wallet.AvailableBalance.Sub(data.Amount)
	}
	wallet.LockedBalance = wallet.LockedBalance.Add(data.Amount)
	if err = w.updateWalletBalances(ctx, tx, wallet.ToDomain()); err != nil {
		return err
	}

	return tx.Commit()
}

func (w *WalletRepository) UnlockBalance(ctx context.Context, userID int64, amount decimal.Decimal, trackingNumber string, description string) (err error) {
	var (
		logger      = pkg.GetLoggerFromContext(ctx).With("scope", "WalletRepository@LockBalance", "user_id", userID, "tracking_number", trackingNumber)
		tx          *sql.Tx
		wallet      *WalletModel
		transaction *TransactionModel
	)

	tx, err = w.db.BeginTx(ctx, &sql.TxOptions{})
	if err != nil {
		logger.Error("error during start transaction", "err", err)
		return errors.NewInternalError(err)
	}
	defer func() {
		if err != nil {
			tx.Rollback()
		}
	}()

	wallet, err = w.findWalletForUser(ctx, tx, userID)
	if err != nil {
		return err
	}

	if wallet.LockedBalance.LessThan(amount) {
		return errors.NewErrorNotEnoughLockedBalance()
	}

	transaction, err = w.findTransactionByTrackingNumber(ctx, tx, wallet.ID, trackingNumber)
	if err != nil {
		if pkg.IsSentinelError(err, errors.ErrorDataNotFound) {
			return errors.NewInternalError(errors.New("invalid transaction"))
		}
		return err
	}

	if transaction.IsUnlockable() {
		return errors.NewErrorTransactionStatusCannotChange(string(transaction.Status), string(enums.TransactionStatusFAILED))
	}

	err = w.changeTransactionStatus(ctx, tx, transaction.ID, enums.TransactionStatusFAILED, description)
	if err != nil {
		return errors.NewInternalError(err)
	}

	wallet.LockedBalance = wallet.LockedBalance.Sub(amount)
	if transaction.ReferenceType != enums.TransactionReferenceTypeINCREASE {
		wallet.AvailableBalance = wallet.AvailableBalance.Add(amount)
	}
	if err = w.updateWalletBalances(ctx, tx, wallet.ToDomain()); err != nil {
		return err
	}

	return tx.Commit()
}

func (w *WalletRepository) CommitLockedBalance(ctx context.Context, userID int64, amount decimal.Decimal, trackingNumber string, description string) (err error) {
	var (
		logger      = pkg.GetLoggerFromContext(ctx).With("scope", "WalletRepository@CommitLockedBalance", "user_id", userID, "tracking_number", trackingNumber)
		tx          *sql.Tx
		wallet      *WalletModel
		transaction *TransactionModel
	)

	tx, err = w.db.BeginTx(ctx, &sql.TxOptions{})
	if err != nil {
		logger.Error("error during start transaction", "err", err)
		return errors.NewInternalError(err)
	}
	defer func() {
		if err != nil {
			tx.Rollback()
		}
	}()

	wallet, err = w.findWalletForUser(ctx, tx, userID)
	if err != nil {
		return err
	}

	transaction, err = w.findTransactionByTrackingNumber(ctx, tx, wallet.ID, trackingNumber)
	if err != nil {
		if pkg.IsSentinelError(err, errors.ErrorDataNotFound) {
			return errors.NewInternalError(errors.New("invalid transaction"))
		}
		return err
	}

	if !transaction.Amount.Equal(amount) {
		return errors.NewErrorAmountProblem(amount.StringFixed(0), transaction.Amount.StringFixed(0))
	}

	if wallet.LockedBalance.LessThan(amount) {
		return errors.NewErrorNotEnoughLockedBalance()
	}

	if transaction.IsUnlockable() {
		return errors.NewErrorTransactionStatusCannotChange(string(transaction.Status), string(enums.TransactionStatusSUCCESS))
	}

	err = w.changeTransactionStatus(ctx, tx, transaction.ID, enums.TransactionStatusSUCCESS, description)
	if err != nil {
		return err
	}

	wallet.LockedBalance = wallet.LockedBalance.Sub(amount)
	if transaction.ReferenceType == enums.TransactionReferenceTypeINCREASE {
		wallet.AvailableBalance = wallet.AvailableBalance.Add(amount)
	}
	if err = w.updateWalletBalances(ctx, tx, wallet.ToDomain()); err != nil {
		return err
	}

	return tx.Commit()
}

func (w *WalletRepository) TransactionPaginate(ctx context.Context, filter domains.WalletTransactionsFilter) (paginate *domains.WalletTransactionsList) {
	var (
		logger  = pkg.GetLoggerFromContext(ctx).With("scope", "WalletRepository@TransactionPaginate")
		err     error
		find    = &TransactionModel{}
		orderBy = "id"
		rows    *sql.Rows
		result  = &domains.WalletTransactionsList{
			Data: make([]*domains.WalletTransaction, 0, filter.PerPage),
			Paginate: domains.Paginate{
				Offset:  filter.Page,
				Limit:   filter.PerPage,
				HasMore: false,
			},
		}
		sort = enums.SortASC
	)

	if filter.Sort.IsValid() {
		sort = filter.Sort
	}
	if filter.OrderBy != "" {
		orderBy = filter.OrderBy
	}
	orderBy = orderBy + " " + sort.String()

	rows, err = squirrel.
		Select(
			"id",
			"wallet_id",
			"transaction_type",
			"reference_type",
			"reference_id",
			"amount",
			"status",
			"tracking_number",
			"description",
			"release_at",
			"created_at",
		).
		From(find.TableName()).
		Where("(? = 0 or wallet_id = ?)", filter.WalletID, filter.WalletID).
		Where("(? = '' or tracking_number = ?)", filter.TrackingNumber, filter.TrackingNumber).
		Where("(? = '' or status = ?)", filter.Status, filter.Status).
		Where("(? = '' or reference_type = ?)", filter.ReferenceType, filter.ReferenceType).
		Where("(? = '' or reference_id = ?)", filter.ReferenceID, filter.ReferenceID).
		Where("(?  or created_at >= ?) ", filter.From.IsZero(), filter.From).
		Where("(?  or created_at <= ?) ", filter.To.IsZero(), filter.To).
		OrderBy(orderBy).
		Limit(filter.PerPage + 1).
		Offset((filter.Page - 1) * filter.PerPage).
		RunWith(w.db).
		QueryContext(ctx)

	if err != nil {
		sentry.CaptureException(err)
		logger.Error("Error during paginate withdraw", "err", err, "filter", filter)
		return result
	}

	defer closeRowsQuery(logger, rows)
	for rows.Next() {
		find = &TransactionModel{}
		err = rows.Scan(
			&find.ID,
			&find.WalletID,
			&find.TransactionType,
			&find.ReferenceType,
			&find.ReferenceID,
			&find.Amount,
			&find.Status,
			&find.TrackingNumber,
			&find.Description,
			&find.ReleaseAt,
			&find.CreatedAt,
		)
		if err != nil {
			sentry.CaptureException(err)
			logger.Error("error during scan rows", "err", err)
			err = nil
		} else {
			result.Data = append(result.Data, find.ToDomain())
		}
	}

	if len(result.Data)-int(filter.PerPage) > 0 {
		result.Data = result.Data[:len(result.Data)-1]
		result.HasMore = true
	}

	return result
}
