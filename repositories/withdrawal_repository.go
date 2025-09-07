package repositories

import (
	"context"
	"database/sql"
	"fmt"
	"github/spshop/wallet/domains"
	"github/spshop/wallet/domains/enums"
	"github/spshop/wallet/errors"
	"github/spshop/wallet/pkg"
	"github/spshop/wallet/repositories/repository_contracts"
	"time"

	"github.com/Masterminds/squirrel"
	"github.com/getsentry/sentry-go"
	"github.com/shopspring/decimal"
)

type WithdrawalModel struct {
	Model
	UserID             int64
	AttemptCount       int64
	Amount             decimal.Decimal
	Status             enums.WithdrawStatus
	TrackingNumber     string
	BankAccount        string
	RefNumber          sql.NullString
	BankTrackingNumber sql.NullString
	Metadata           sql.RawBytes
	SubmittedAt        *time.Time
}

func NewWithdrawalModelFromDomain(withdrawal *domains.Withdrawal) *WithdrawalModel {
	model := &WithdrawalModel{
		Model: Model{
			Identifier{ID: withdrawal.ID},
			Dates{CreatedAt: withdrawal.CreatedAt, UpdatedAt: withdrawal.UpdatedAt},
		},
		UserID:         withdrawal.UserID,
		Amount:         withdrawal.Amount,
		Status:         withdrawal.Status,
		TrackingNumber: withdrawal.TrackingNumber,
		BankAccount:    withdrawal.BankAccount,
		Metadata:       withdrawal.Metadata,
		SubmittedAt:    withdrawal.SubmittedAt,
		AttemptCount:   withdrawal.AttemptCount,
	}

	if withdrawal.BankTrackingNumber != "" {
		model.BankTrackingNumber = sql.NullString{
			String: withdrawal.BankTrackingNumber,
			Valid:  true,
		}
	}
	if withdrawal.RefNumber != "" {
		model.BankTrackingNumber = sql.NullString{
			String: withdrawal.RefNumber,
			Valid:  true,
		}
	}

	return model
}

func (w *WithdrawalModel) TableName() string {
	return "withdrawals"
}

func (w *WithdrawalModel) ToDomain() *domains.Withdrawal {
	if w == nil {
		return nil
	}

	return &domains.Withdrawal{
		ID:                 w.ID,
		UserID:             w.UserID,
		Amount:             w.Amount,
		Status:             w.Status,
		TrackingNumber:     w.TrackingNumber,
		BankAccount:        w.BankAccount,
		RefNumber:          w.RefNumber.String,
		BankTrackingNumber: w.BankTrackingNumber.String,
		Metadata:           w.Metadata,
		SubmittedAt:        w.SubmittedAt,
		CreatedAt:          w.CreatedAt,
		UpdatedAt:          w.UpdatedAt,
	}
}

type WithdrawalRepository struct {
	db *sql.DB
}

func NewWithdrawalRepository(db *sql.DB) repository_contracts.WithdrawalsRepository {
	return &WithdrawalRepository{db: db}
}

func (w *WithdrawalRepository) Create(ctx context.Context, withdraw *domains.Withdrawal) (created *domains.Withdrawal, err error) {
	var (
		logger       = pkg.GetLoggerFromContext(ctx).With("scope", "WithdrawalRepository@Create")
		tmp          = NewWithdrawalModelFromDomain(withdraw)
		result       sql.Result
		lastInsertID int64
	)

	result, err = squirrel.
		Insert(tmp.TableName()).
		Columns(
			"user_id",
			"amount",
			"status",
			"tracking_number",
			"bank_account",
			"ref_number",
			"bank_tracking_number",
			"metadata",
			"submitted_at",
		).
		Values(
			tmp.UserID,
			tmp.Amount,
			tmp.Status,
			tmp.TrackingNumber,
			tmp.BankAccount,
			tmp.RefNumber,
			tmp.BankTrackingNumber,
			tmp.Metadata,
			tmp.SubmittedAt,
		).
		RunWith(w.db).
		ExecContext(ctx)

	if err != nil {
		if isUniqueConstraintViolation(err) {
			logger.Error("mysql [DUPLICATE] error during insert withdraw:", "tracking_number", withdraw.TrackingNumber, "err", err)
			return nil, errors.NewErrorDuplicateWithdrawTrackingNumber("tracking_number", "The tracking_number exists")
		}
		logger.Error("Error during insert withdraw", "err", err, "withdraw", withdraw)
		sentry.CaptureException(fmt.Errorf("failed to insert withdraw: {user_id: %d  tracking_number: %s  amount: %s error %v", withdraw.UserID, withdraw.TrackingNumber, withdraw.Amount.StringFixed(2), err))

		return nil, errors.NewInternalError(err)
	}

	lastInsertID, err = result.LastInsertId()
	if err != nil {
		logger.Error("Error during get last insert id withdraw", "err", err, "withdraw", withdraw)
		return nil, errors.NewInternalError(err)
	}

	withdraw.ID = lastInsertID
	withdraw.CreatedAt = time.Now()
	withdraw.UpdatedAt = time.Now()

	return withdraw, nil
}

func (w *WithdrawalRepository) Save(ctx context.Context, withdraw *domains.Withdrawal) (err error) {
	var (
		logger = pkg.GetLoggerFromContext(ctx).With("scope", "WithdrawalRepository@Save")
		tmp    = NewWithdrawalModelFromDomain(withdraw)
		rows   int64
		query  sql.Result
	)

	query, err = squirrel.Update(tmp.TableName()).
		Where("id = ?", tmp.ID).
		Set("status", tmp.Status).
		Set("submitted_at", tmp.SubmittedAt).
		Set("metadata", tmp.Metadata).
		Set("ref_number", tmp.RefNumber).
		Set("bank_tracking_number", tmp.BankTrackingNumber).
		Set("attempt_count", tmp.AttemptCount).
		RunWith(w.db).
		ExecContext(ctx)

	if err != nil {
		sentry.CaptureException(err)
		logger.Error("error during update withdraw", "err", err, "withdraw_id", withdraw.ID)
		return errors.NewInternalError(err)
	}

	if rows, err = query.RowsAffected(); err != nil {
		return errors.NewInternalError(err)
	} else if rows <= 0 {
		return errors.NewInternalError(fmt.Errorf("no rows affected"))
	}

	return nil
}

func (w *WithdrawalRepository) FindByID(ctx context.Context, ID int64) (withdraw *domains.Withdrawal, err error) {
	var (
		logger = pkg.GetLoggerFromContext(ctx).With("scope", "WithdrawalRepository@FindByID")
		found  = &WithdrawalModel{}
		rows   *sql.Rows
	)
	rows, err = squirrel.
		Select(
			"id",
			"user_id",
			"amount",
			"status",
			"tracking_number",
			"bank_account",
			"ref_number",
			"bank_tracking_number",
			"metadata",
			"submitted_at",
			"created_at",
			"updated_at",
		).
		From(found.TableName()).
		Where("id = ?", ID).
		RunWith(w.db).
		QueryContext(ctx)

	if err != nil {
		logger.Error("Error during get withdraw", "err", err, "id", ID)
		return nil, errors.NewInternalError(err)
	}
	defer closeRowsQuery(logger, rows)
	if !rows.Next() {
		// No rows found
		return nil, errors.NewDataNotFoundError()
	}

	if err = rows.Scan(
		&found.ID,
		&found.UserID,
		&found.Amount,
		&found.Status,
		&found.TrackingNumber,
		&found.BankAccount,
		&found.RefNumber,
		&found.BankTrackingNumber,
		&found.Metadata,
		&found.SubmittedAt,
		&found.CreatedAt,
		&found.UpdatedAt,
	); err != nil {
		logger.Error("Error scanning order row", "err", err, "id", ID)
		sentry.CaptureException(err)
		return nil, errors.NewInternalError(err)
	}

	return found.ToDomain(), nil
}

func (w *WithdrawalRepository) FindByTrackingNumber(ctx context.Context, trackingNumber string) (withdraw *domains.Withdrawal, err error) {
	var (
		logger = pkg.GetLoggerFromContext(ctx).With("scope", "WithdrawalRepository@FindByTrackingNumber")
		found  = &WithdrawalModel{}
		rows   *sql.Rows
	)
	rows, err = squirrel.
		Select(
			"id",
			"user_id",
			"amount",
			"status",
			"tracking_number",
			"bank_account",
			"ref_number",
			"bank_tracking_number",
			"metadata",
			"submitted_at",
			"created_at",
			"updated_at",
		).
		From(found.TableName()).
		Where("tracking_number = ?", trackingNumber).
		RunWith(w.db).
		QueryContext(ctx)

	if err != nil {
		logger.Error("Error during get withdraw", "err", err, "tracking_number", trackingNumber)
		return nil, errors.NewInternalError(err)
	}
	defer closeRowsQuery(logger, rows)
	if !rows.Next() {
		// No rows found
		return nil, errors.NewDataNotFoundError()
	}

	if err = rows.Scan(
		&found.ID,
		&found.UserID,
		&found.Amount,
		&found.Status,
		&found.TrackingNumber,
		&found.BankAccount,
		&found.RefNumber,
		&found.BankTrackingNumber,
		&found.Metadata,
		&found.SubmittedAt,
		&found.CreatedAt,
		&found.UpdatedAt,
	); err != nil {
		logger.Error("Error scanning order row", "err", err, "tracking_number", trackingNumber)
		sentry.CaptureException(err)
		return nil, errors.NewInternalError(err)
	}

	return found.ToDomain(), nil
}

func (w *WithdrawalRepository) Paginate(ctx context.Context, filter domains.WithdrawalsFilter) (paginate *domains.WithdrawalsList) {
	var (
		logger  = pkg.GetLoggerFromContext(ctx).With("scope", "WithdrawalRepository@FindByID")
		err     error
		found   = &WithdrawalModel{}
		orderBy = "id"
		rows    *sql.Rows
		result  = &domains.WithdrawalsList{
			Data: make([]*domains.Withdrawal, 0, filter.PerPage),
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
			"user_id",
			"amount",
			"status",
			"tracking_number",
			"bank_account",
			"ref_number",
			"bank_tracking_number",
			"metadata",
			"submitted_at",
			"created_at",
			"updated_at",
		).
		From(found.TableName()).
		Where("(? = 0 or user_id = ?)", filter.UserID, filter.UserID).
		Where("(? = '' or bank_account = ?)", filter.BankAccount, filter.BankAccount).
		Where("(? = '' or tracking_number = ?)", filter.TrackingNumber, filter.TrackingNumber).
		Where("(? = '' or status = ?)", filter.Status, filter.Status).
		Where("(? = '' or status = ?)", filter.Status, filter.Status).
		Where("((? = '' or created_at >= ?) and (? = '' or created_at <= ?))",
			filter.From, filter.From, filter.To, filter.To).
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
		found = &WithdrawalModel{}
		err = rows.Scan(
			&found.ID,
			&found.UserID,
			&found.Amount,
			&found.Status,
			&found.TrackingNumber,
			&found.BankAccount,
			&found.RefNumber,
			&found.BankTrackingNumber,
			&found.Metadata,
			&found.SubmittedAt,
			&found.CreatedAt,
			&found.UpdatedAt,
		)
		if err != nil {
			sentry.CaptureException(err)
			logger.Error("error during scan rows", "err", err)
			err = nil
		} else {
			result.Data = append(result.Data, found.ToDomain())
		}
	}

	if uint64(len(result.Data))-filter.PerPage > 0 {
		result.Data = result.Data[:len(result.Data)-1]
		result.HasMore = true
	}

	return result
}
