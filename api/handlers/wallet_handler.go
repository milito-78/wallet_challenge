package handlers

import (
	"net/http"
	"strconv"
	"time"

	"github.com/milito-78/wallet_challenge/api/requests"
	"github.com/milito-78/wallet_challenge/api/resources"
	"github.com/milito-78/wallet_challenge/domains"
	"github.com/milito-78/wallet_challenge/domains/enums"
	"github.com/milito-78/wallet_challenge/dto"
	"github.com/milito-78/wallet_challenge/errors"
	"github.com/milito-78/wallet_challenge/use_cases"

	"github.com/go-playground/validator/v10"
	"github.com/labstack/echo/v4"
)

type WalletHandler struct {
	walletUseCase *use_cases.WalletUseCase
}

func NewWalletHandler(walletUseCase *use_cases.WalletUseCase) *WalletHandler {
	return &WalletHandler{walletUseCase: walletUseCase}
}

// Credit godoc
// @Summary Credit wallet
// @Description Increase user wallet balance
// @Tags wallet
// @Accept json
// @Produce json
// @Param uid path int true "User ID"
// @Param data body requests.CreditRequest true "Credit payload"
// @Success 201 {object} resources.CreditResponse
// @Failure 400 {object} resources.ErrorResponse
// @Failure 422 {object} resources.ValidationErrorResponse
// @Router /v1/wallet/{uid}/credit [post]
func (s WalletHandler) Credit(c echo.Context) error {
	uid, err := strconv.ParseInt(c.Param("uid"), 10, 64)
	if err != nil {
		return resources.ToEchoErrorResponse(c, errors.NewRouteNotFoundError())
	}

	var req requests.CreditRequest
	if err = c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, resources.NewError("Bad Request", err.(*echo.HTTPError).Message.(string)))
	}
	if err = c.Validate(req); err != nil {
		return resources.ToEchoErrorResponse(c, errors.NewBindingRequestError(err.(validator.ValidationErrors)))
	}

	var releaseAt *time.Time
	if !time.Time(req.ReleaseAt).IsZero() {
		releaseAt = (*time.Time)(&req.ReleaseAt)
	}

	txID, err := s.walletUseCase.Credit(c.Request().Context(), dto.IncreaseBalanceDTO{
		UserID:         uid,
		Amount:         req.GetAmount(),
		TrackingNumber: req.TrackingNumber,
	}, releaseAt)
	if err != nil {
		return resources.ToEchoErrorResponse(c, err)
	}

	if releaseAt != nil {
		return c.JSON(http.StatusAccepted, resources.NewCreditResponse(
			uid, req.GetAmount(), txID, releaseAt, resources.BaseResponse{
				Message: "Increasing balance is processing",
				Success: true,
			},
		))
	}

	return c.JSON(http.StatusCreated, resources.NewCreditResponse(
		uid, req.GetAmount(), txID, releaseAt, resources.BaseResponse{
			Message: "Increasing balance was processed successfully",
			Success: true,
		},
	))
}

// GetBalance godoc
// @Summary Get balance
// @Description Get user wallet balances
// @Tags wallet
// @Produce json
// @Param uid path int true "User ID"
// @Success 200 {object} resources.WalletResponse
// @Failure 404 {object} resources.ErrorResponse
// @Router /v1/wallet/{uid} [get]
func (s WalletHandler) GetBalance(c echo.Context) error {
	uid, err := strconv.ParseInt(c.Param("uid"), 10, 64)
	if err != nil {
		return resources.ToEchoErrorResponse(c, errors.NewRouteNotFoundError())
	}
	wallet, err := s.walletUseCase.GetWalletForUser(c.Request().Context(), uid)
	if err != nil {
		return resources.ToEchoErrorResponse(c, err)
	}
	return c.JSON(http.StatusOK, resources.NewWalletResponse(wallet, "Successful", true))
}

// Transactions godoc
// @Summary List transactions
// @Description List user wallet transactions with filters
// @Tags wallet
// @Produce json
// @Param uid path int true "User ID"
// @Param tracking_number query string false "Tracking Number"
// @Param status query string false "Status"
// @Param reference_type query string false "Reference Type"
// @Param reference_id query int false "Reference ID"
// @Param from query string false "From (2006-01-02 15:04:05)"
// @Param to query string false "To (2006-01-02 15:04:05)"
// @Param page query int false "Page"
// @Param per_page query int false "Per Page"
// @Success 200 {object} resources.TransactionPaginateResponse
// @Failure 400 {object} resources.ErrorResponse
// @Router /v1/wallet/{uid}/transactions [get]
func (s WalletHandler) Transactions(c echo.Context) error {
	uid, err := strconv.ParseInt(c.Param("uid"), 10, 64)
	if err != nil {
		return resources.ToEchoErrorResponse(c, errors.NewRouteNotFoundError())
	}

	var req requests.TransactionFilter
	if err = c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, resources.NewError("Bad Request", err.(*echo.HTTPError).Message.(string)))
	}
	if err = c.Validate(req); err != nil {
		return resources.ToEchoErrorResponse(c, errors.NewBindingRequestError(err.(validator.ValidationErrors)))
	}

	wallet, err := s.walletUseCase.GetWalletForUser(c.Request().Context(), uid)
	if err != nil {
		return resources.ToEchoErrorResponse(c, err)
	}

	transactions := s.walletUseCase.TransactionsList(c.Request().Context(), domains.WalletTransactionsFilter{
		WalletID:       wallet.ID,
		TrackingNumber: req.TrackingNumber,
		Status:         enums.TransactionStatus(req.Status),
		ReferenceType:  enums.TransactionReferenceType(req.ReferenceType),
		ReferenceID:    req.ReferenceID,
		From:           time.Time(req.From),
		To:             time.Time(req.To),
		Page:           req.Page,
		PerPage:        req.PerPage,
		OrderBy:        "created_at",
		Sort:           enums.SortDESC,
	})
	return c.JSON(http.StatusOK, resources.NewTransactionPaginateResponse(transactions))
}

// Withdraw godoc
// @Summary Withdraw
// @Description Request a withdrawal
// @Tags wallet
// @Accept json
// @Produce json
// @Param uid path int true "User ID"
// @Param data body requests.WithdrawRequest true "Withdraw payload"
// @Success 202 {object} resources.WithdrawResponse
// @Failure 400 {object} resources.ErrorResponse
// @Failure 422 {object} resources.ValidationErrorResponse
// @Router /v1/wallet/{uid}/withdraw [post]
func (s WalletHandler) Withdraw(c echo.Context) error {
	uid, err := strconv.ParseInt(c.Param("uid"), 10, 64)
	if err != nil {
		return resources.ToEchoErrorResponse(c, errors.NewRouteNotFoundError())
	}

	var req requests.WithdrawRequest
	if err = c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, resources.NewError("Bad Request", err.(*echo.HTTPError).Message.(string)))
	}
	if err = c.Validate(req); err != nil {
		return resources.ToEchoErrorResponse(c, errors.NewBindingRequestError(err.(validator.ValidationErrors)))
	}

	withdraw, err := s.walletUseCase.RequestWithdraw(c.Request().Context(), &domains.Withdrawal{
		UserID:         uid,
		Amount:         req.GetAmount(),
		BankAccount:    req.BankAccount,
		TrackingNumber: req.TrackingNumber,
	})
	if err != nil {
		return resources.ToEchoErrorResponse(c, err)
	}

	return c.JSON(http.StatusAccepted, resources.NewWithdrawResponse(
		withdraw, resources.BaseResponse{
			Message: "Withdraw has been stored. Waiting for process in 72h",
			Success: true,
		},
	))
}
