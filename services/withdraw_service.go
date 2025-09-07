package services

import (
	"context"
	"time"

	"github.com/milito-78/wallet_challenge/domains"
	"github.com/milito-78/wallet_challenge/domains/enums"
	"github.com/milito-78/wallet_challenge/errors"
	"github.com/milito-78/wallet_challenge/repositories/repository_contracts"
)

type WithdrawService struct {
	repo repository_contracts.WithdrawalsRepository
}

func NewWithdrawService(repo repository_contracts.WithdrawalsRepository) *WithdrawService {
	return &WithdrawService{
		repo: repo,
	}
}

func (s *WithdrawService) RequestWithdraw(ctx context.Context, withdraw *domains.Withdrawal) (*domains.Withdrawal, error) {
	return s.repo.Create(ctx, withdraw)
}

func (s *WithdrawService) GetWithdrawByID(ctx context.Context, ID int64) (*domains.Withdrawal, error) {
	return s.repo.FindByID(ctx, ID)
}

func (s *WithdrawService) GetWithdrawByTrackingNumber(ctx context.Context, trackingNumber string) (*domains.Withdrawal, error) {
	return s.repo.FindByTrackingNumber(ctx, trackingNumber)
}

func (s *WithdrawService) StartProcessingWithdraw(ctx context.Context, trackingNumber string, metadata []byte) (*domains.Withdrawal, error) {
	withdraw, err := s.GetWithdrawByTrackingNumber(ctx, trackingNumber)
	if err != nil {
		return withdraw, err
	}

	if withdraw.ReachMaxAttempt() {
		return withdraw, errors.NewErrorWithdrawMaxAttempts()
	}

	if withdraw.Status == enums.WithdrawStatusPENDING {
		withdraw.AttemptCount++
		withdraw.Metadata = metadata
		return withdraw, s.Save(ctx, withdraw)
	}

	if withdraw.Status != enums.WithdrawStatusCREATED {
		return withdraw, errors.NewErrorWithdrawIsNotStartable()
	}

	withdraw.AttemptCount++
	withdraw.Status = enums.WithdrawStatusPENDING
	withdraw.Metadata = metadata

	return withdraw, s.Save(ctx, withdraw)
}

func (s *WithdrawService) ApproveWithdraw(ctx context.Context, trackingNumber, refNumber, bankTrackingNumber string) error {
	withdraw, err := s.GetWithdrawByTrackingNumber(ctx, trackingNumber)
	if err != nil {
		return err
	}

	if withdraw.Status != enums.WithdrawStatusPENDING {
		return errors.NewInternalError(errors.New("status is not pending"))
	}

	withdraw.Status = enums.WithdrawStatusSUCCESS
	now := time.Now()
	withdraw.SubmittedAt = &now
	withdraw.BankTrackingNumber = bankTrackingNumber
	withdraw.RefNumber = refNumber

	return s.Save(ctx, withdraw)
}

func (s *WithdrawService) Save(ctx context.Context, withdraw *domains.Withdrawal) error {
	return s.repo.Save(ctx, withdraw)
}

func (s *WithdrawService) RejectWithdraw(ctx context.Context, trackingNumber string, metadata []byte) error {
	withdraw, err := s.GetWithdrawByTrackingNumber(ctx, trackingNumber)
	if err != nil {
		return err
	}

	if withdraw.Status != enums.WithdrawStatusPENDING {
		return errors.NewInternalError(errors.New("status is not pending"))
	}

	withdraw.Status = enums.WithdrawStatusCANCELED
	withdraw.Metadata = metadata

	return s.Save(ctx, withdraw)
}
