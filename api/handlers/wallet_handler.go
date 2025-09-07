package handlers

import (
	"github/spshop/wallet/api/requests"
	"github/spshop/wallet/api/resources"
	"github/spshop/wallet/domains"
	"github/spshop/wallet/domains/enums"
	"github/spshop/wallet/dto"
	"github/spshop/wallet/errors"
	"github/spshop/wallet/use_cases"
	"net/http"
	"strconv"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/labstack/echo/v4"
)

type WalletHandler struct {
	walletUseCase *use_cases.WalletUseCase
}

func NewWalletHandler(walletUseCase *use_cases.WalletUseCase) *WalletHandler {
	return &WalletHandler{walletUseCase: walletUseCase}
}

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
