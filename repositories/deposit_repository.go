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

type DepositModel struct {
	Model
	UserID         int64
	Amount         decimal.Decimal
	Status         enums.DepositStatus
	TrackingNumber string
	BankAccount    string
	RefNumber      string
	Metadata       sql.RawBytes
}

func (d *DepositModel) TableName() string {
	return "deposits"
}

func (d *DepositModel) ToDomain() *domains.Deposit {
	if d == nil {
		return nil
	}

	return &domains.Deposit{
		ID:             d.ID,
		UserID:         d.UserID,
		Amount:         d.Amount,
		Status:         d.Status,
		TrackingNumber: d.TrackingNumber,
		BankAccount:    d.BankAccount,
		RefNumber:      d.RefNumber,
		Metadata:       d.Metadata,
		CreatedAt:      d.CreatedAt,
		UpdatedAt:      d.UpdatedAt,
	}
}

type DepositRepository struct {
	db *sql.DB
}

func NewDepositRepository(db *sql.DB) repository_contracts.DepositRepository {
	return &DepositRepository{db: db}
}

func (r *DepositRepository) Create(ctx context.Context, deposit *domains.Deposit) (created *domains.Deposit, err error) {
	var (
		logger       = pkg.GetLoggerFromContext(ctx).With("scope", "DepositRepository@Create")
		tmp          = DepositModel{}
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
			"metadata",
		).
		Values(
			deposit.UserID,
			deposit.Amount,
			deposit.Status,
			deposit.TrackingNumber,
			deposit.BankAccount,
			deposit.RefNumber,
			deposit.Metadata,
		).
		RunWith(r.db).
		ExecContext(ctx)

	if err != nil {
		if isUniqueConstraintViolation(err) {
			logger.Error("mysql [DUPLICATE] error during insert deposit:", "tracking_number", deposit.TrackingNumber, "err", err)
			return nil, errors.NewInternalError(err)
		}
		logger.Error("Error during insert deposit", "err", err, "deposit", deposit)
		sentry.CaptureException(fmt.Errorf("failed to insert deposit: {user_id: %d tracking_number: %s amount: %s error %v}", deposit.UserID, deposit.TrackingNumber, deposit.Amount.StringFixed(2), err))
		return nil, errors.NewInternalError(err)
	}

	lastInsertID, err = result.LastInsertId()
	if err != nil {
		logger.Error("Error getting last insert id for deposit", "err", err, "deposit", deposit)
		return nil, errors.NewInternalError(err)
	}

	deposit.ID = lastInsertID
	deposit.CreatedAt = time.Now()
	deposit.UpdatedAt = time.Now()

	return deposit, nil
}

func (r *DepositRepository) Save(ctx context.Context, deposit *domains.Deposit) (err error) {
	var (
		logger = pkg.GetLoggerFromContext(ctx).With("scope", "DepositRepository@Save")
		tmp    DepositModel
		rows   int64
		query  sql.Result
	)

	query, err = squirrel.Update(tmp.TableName()).
		Where("id = ?", deposit.ID).
		Set("status", deposit.Status).
		Set("ref_number", deposit.RefNumber).
		Set("metadata", deposit.Metadata).
		RunWith(r.db).
		ExecContext(ctx)

	if err != nil {
		sentry.CaptureException(err)
		logger.Error("Error updating deposit", "err", err, "deposit_id", deposit.ID)
		return errors.NewInternalError(err)
	}

	if rows, err = query.RowsAffected(); err != nil {
		return errors.NewInternalError(err)
	} else if rows <= 0 {
		return errors.NewInternalError(fmt.Errorf("no rows affected"))
	}

	return nil
}

func (r *DepositRepository) FindByID(ctx context.Context, ID int64) (deposit *domains.Deposit, err error) {
	var (
		logger = pkg.GetLoggerFromContext(ctx).With("scope", "DepositRepository@FindByID")
		found  = &DepositModel{}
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
			"metadata",
			"created_at",
			"updated_at",
		).
		From(found.TableName()).
		Where("id = ?", ID).
		RunWith(r.db).
		QueryContext(ctx)

	if err != nil {
		logger.Error("Error getting deposit by id", "err", err, "id", ID)
		return nil, errors.NewInternalError(err)
	}
	defer closeRowsQuery(logger, rows)

	if !rows.Next() {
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
		&found.Metadata,
		&found.CreatedAt,
		&found.UpdatedAt,
	); err != nil {
		logger.Error("Error scanning deposit row", "err", err, "id", ID)
		sentry.CaptureException(err)
		return nil, errors.NewInternalError(err)
	}

	return found.ToDomain(), nil
}

func (r *DepositRepository) FindByTrackingNumber(ctx context.Context, trackingNumber string) (deposit *domains.Deposit, err error) {
	var (
		logger = pkg.GetLoggerFromContext(ctx).With("scope", "DepositRepository@FindByTrackingNumber")
		found  = &DepositModel{}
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
			"metadata",
			"created_at",
			"updated_at",
		).
		From(found.TableName()).
		Where("tracking_number = ?", trackingNumber).
		RunWith(r.db).
		QueryContext(ctx)

	if err != nil {
		logger.Error("Error getting deposit by tracking_number", "err", err, "tracking_number", trackingNumber)
		return nil, errors.NewInternalError(err)
	}
	defer closeRowsQuery(logger, rows)

	if !rows.Next() {
		return nil, errors.NewDataNotFoundError()
	}

	if err = rows.Scan(&found.ID, &found.UserID, &found.Amount, &found.Status, &found.TrackingNumber, &found.BankAccount, &found.RefNumber, &found.Metadata, &found.CreatedAt, &found.UpdatedAt); err != nil {
		logger.Error("Error scanning deposit row", "err", err, "tracking_number", trackingNumber)
		sentry.CaptureException(err)
		return nil, errors.NewInternalError(err)
	}

	return found.ToDomain(), nil
}

func (r *DepositRepository) Paginate(ctx context.Context, filter domains.DepositsFilter) (paginate *domains.DepositsList) {
	var (
		logger  = pkg.GetLoggerFromContext(ctx).With("scope", "DepositRepository@Paginate")
		err     error
		found   = &DepositModel{}
		orderBy = "id"
		rows    *sql.Rows
		result  = &domains.DepositsList{
			Data: make([]*domains.Deposit, 0, filter.PerPage),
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
			"metadata",
			"created_at",
			"updated_at",
		).
		From(found.TableName()).
		Where("(? = 0 or user_id = ?)", filter.UserID, filter.UserID).
		Where("(? = '' or bank_account = ?)", filter.BankAccount, filter.BankAccount).
		Where("(? = '' or tracking_number = ?)", filter.TrackingNumber, filter.TrackingNumber).
		Where("(? = '' or status = ?)", filter.Status, filter.Status).
		OrderBy(orderBy).
		Limit(filter.PerPage + 1).
		Offset((filter.Page - 1) * filter.PerPage).
		RunWith(r.db).
		QueryContext(ctx)

	if err != nil {
		sentry.CaptureException(err)
		logger.Error("Error during paginate deposit", "err", err, "filter", filter)
		return result
	}
	defer closeRowsQuery(logger, rows)

	for rows.Next() {
		found = &DepositModel{}
		err = rows.Scan(&found.ID, &found.UserID, &found.Amount, &found.Status, &found.TrackingNumber, &found.BankAccount, &found.RefNumber, &found.Metadata, &found.CreatedAt, &found.UpdatedAt)
		if err != nil {
			sentry.CaptureException(err)
			logger.Error("Error scanning deposit row during paginate", "err", err)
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
