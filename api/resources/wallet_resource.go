package resources

import (
	"github.com/milito-78/wallet_challenge/domains"
	"time"

	"github.com/shopspring/decimal"
)

type WithdrawResource struct {
	ID                 int64      `json:"id"`
	UserID             int64      `json:"user_id"`
	Amount             string     `json:"amount"`
	Status             string     `json:"status"`
	AttemptCount       int64      `json:"attempt_count"`
	BankAccount        string     `json:"bank_account"`
	TrackingNumber     string     `json:"tracking_number"`
	RefNumber          string     `json:"ref_number"`
	BankTrackingNumber string     `json:"bank_tracking_number"`
	SubmittedAt        *time.Time `json:"submitted_at"`
	CreatedAt          time.Time  `json:"created_at"`
	UpdatedAt          time.Time  `json:"updated_at"`
}

func NewWithdrawResource(withdraw *domains.Withdrawal) *WithdrawResource {
	return &WithdrawResource{
		ID:                 withdraw.ID,
		UserID:             withdraw.UserID,
		Amount:             withdraw.Amount.StringFixed(0),
		Status:             string(withdraw.Status),
		AttemptCount:       withdraw.AttemptCount,
		BankAccount:        withdraw.BankAccount,
		TrackingNumber:     withdraw.TrackingNumber,
		RefNumber:          withdraw.RefNumber,
		BankTrackingNumber: withdraw.BankTrackingNumber,
		SubmittedAt:        withdraw.SubmittedAt,
		CreatedAt:          withdraw.CreatedAt,
		UpdatedAt:          withdraw.UpdatedAt,
	}
}

type WithdrawResponse struct {
	Data *WithdrawResource `json:"data"`
	BaseResponse
}

func NewWithdrawResponse(withdraw *domains.Withdrawal, baseResponse BaseResponse) *WithdrawResponse {
	return &WithdrawResponse{Data: NewWithdrawResource(withdraw), BaseResponse: baseResponse}
}

type CreditResource struct {
	UserID         int64      `json:"user_id"`
	Amount         string     `json:"amount"`
	TrackingNumber string     `json:"tracking_number"`
	ReleaseAt      *time.Time `json:"release_at,omitempty"`
}

func NewCreditResource(userID int64, amount decimal.Decimal, trackingNumber string, releaseAt *time.Time) *CreditResource {
	return &CreditResource{UserID: userID, Amount: amount.StringFixed(0), TrackingNumber: trackingNumber, ReleaseAt: releaseAt}
}

type CreditResponse struct {
	Data *CreditResource `json:"data"`
	BaseResponse
}

func NewCreditResponse(userID int64, amount decimal.Decimal, trackingNumber string, releaseAt *time.Time, baseResponse BaseResponse) *CreditResponse {
	return &CreditResponse{Data: NewCreditResource(userID, amount, trackingNumber, releaseAt), BaseResponse: baseResponse}
}

type WalletResource struct {
	ID               int64     `json:"id,omitempty"`
	UserID           int64     `json:"user_id,omitempty"`
	AvailableBalance string    `json:"available_balance"`
	LockedBalance    string    `json:"locked_balance"`
	UpdatedAt        time.Time `json:"updated_at"`
}

func NewWalletResource(wallet *domains.Wallet) *WalletResource {
	return &WalletResource{
		ID:               wallet.ID,
		UserID:           wallet.UserID,
		AvailableBalance: wallet.AvailableBalance.StringFixed(0),
		LockedBalance:    wallet.LockedBalance.StringFixed(0),
		UpdatedAt:        wallet.UpdatedAt,
	}
}

type WalletResponse struct {
	Data *WalletResource `json:"data"`
	BaseResponse
}

func NewWalletResponse(wallet *domains.Wallet, message string, success bool) *WalletResponse {
	return &WalletResponse{
		Data: NewWalletResource(wallet),
		BaseResponse: BaseResponse{
			Message: message,
			Success: success,
		},
	}
}

type TransactionResource struct {
	ID              int64      `json:"id"`
	WalletID        int64      `json:"wallet_id"`
	TransactionType int8       `json:"transaction_type"`
	Amount          string     `json:"amount"`
	Status          string     `json:"status"`
	ReferenceType   string     `json:"reference_type"`
	ReferenceID     *int64     `json:"reference_id,omitempty"`
	TrackingNumber  string     `json:"tracking_number"`
	Description     string     `json:"description"`
	ReleaseAt       *time.Time `json:"release_at"`
	CreatedAt       time.Time  `json:"updated_at"`
}

func NewTransactionResource(transaction *domains.WalletTransaction) *TransactionResource {
	return &TransactionResource{
		ID:              transaction.ID,
		WalletID:        transaction.WalletID,
		TransactionType: int8(transaction.TransactionType),
		Amount:          transaction.Amount.StringFixed(0),
		Status:          string(transaction.Status),
		ReferenceType:   string(transaction.ReferenceType),
		ReferenceID:     transaction.ReferenceID,
		TrackingNumber:  transaction.TrackingNumber,
		Description:     transaction.Description,
		ReleaseAt:       transaction.ReleaseAt,
		CreatedAt:       transaction.CreatedAt,
	}
}

type TransactionPaginateResponse struct {
	BaseResponse
	MetaData
	Data []*TransactionResource
}

func NewTransactionPaginateResponse(list *domains.WalletTransactionsList) *TransactionPaginateResponse {
	data := make([]*TransactionResource, 0, len(list.Data))
	for _, transaction := range list.Data {
		data = append(data, NewTransactionResource(transaction))
	}

	return &TransactionPaginateResponse{
		BaseResponse: BaseResponse{
			Message: "Successful",
			Success: true,
		},
		MetaData: MetaData{
			Page:             list.Offset,
			PerPage:          list.Limit,
			NextPage:         list.HasMore,
			PrevPage:         list.Offset != 1,
			Count:            len(list.Data),
			IsSimplePaginate: list.HasMore,
		},
		Data: data,
	}
}
