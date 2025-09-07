package resources

import (
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/milito-78/wallet_challenge/errors"
	"github.com/milito-78/wallet_challenge/pkg"

	"github.com/labstack/echo/v4"
)

type JSONTime time.Time

func (t *JSONTime) MarshalJSON() ([]byte, error) {
	if t == nil {
		return nil, nil
	}
	stamp := fmt.Sprintf("\"%s\"", time.Time(*t).Format("2006-01-02T15:04:05Z"))
	return []byte(stamp), nil
}

type MetaData struct {
	Page             uint64 `json:"page"`
	PerPage          uint64 `json:"per_page"`
	NextPage         bool   `json:"next_page"`
	PrevPage         bool   `json:"prev_page"`
	Count            int    `json:"count"`
	IsSimplePaginate bool   `json:"is_simple_paginate"`
}

type BaseResponse struct {
	Message string `json:"message"`
	Success bool   `json:"success"`
}

type ErrorResponse struct {
	BaseResponse
	Error []string `json:"errors"`
}

type ValidationErrorResponse struct {
	ErrorResponse
	Bags map[string][]any `json:"bags"`
}

func NewMessage(message string, success bool) BaseResponse {
	return BaseResponse{
		Message: message,
		Success: success,
	}
}

func NewError(message string, errors ...string) ErrorResponse {
	return ErrorResponse{
		BaseResponse: BaseResponse{
			Message: message,
			Success: false,
		},
		Error: errors,
	}
}

func NewInternalError(errors ...string) ErrorResponse {
	return ErrorResponse{
		BaseResponse: BaseResponse{
			Message: "Internal Error",
			Success: false,
		},
		Error: errors,
	}
}

func NewNotFoundError(errors ...string) ErrorResponse {
	return ErrorResponse{
		BaseResponse: BaseResponse{
			Message: "Not found",
			Success: false,
		},
		Error: errors,
	}
}

func ToEchoErrorResponse(c echo.Context, err error) error {
	if err == nil {
		return c.NoContent(http.StatusNoContent)
	}

	var customType *pkg.Error
	res := ErrorResponse{}
	switch {
	case errors.As(err, &customType):
		res.BaseResponse.Success = false
		res.BaseResponse.Message = customType.Message
		if toHttpStatusCode(customType.Code) == http.StatusUnprocessableEntity {
			return c.JSON(http.StatusUnprocessableEntity, ValidationErrorResponse{
				ErrorResponse: res,
				Bags:          customType.Metadata,
			})
		}
		res.Error = append(res.Error, customType.GetSentinel().Error())
		return c.JSON(toHttpStatusCode(customType.Code), res)
	default:
		res.BaseResponse.Success = false
		res.BaseResponse.Message = err.Error()
		return c.JSON(http.StatusInternalServerError, res)
	}
}

func toHttpStatusCode(eType pkg.ErrorCode) int {
	switch eType {
	case pkg.ErrorTypeInternal:
		return http.StatusInternalServerError
	case pkg.ErrorTypeBadRequest:
		return http.StatusBadRequest
	case pkg.ErrorTypeValidation:
		return http.StatusUnprocessableEntity
	case pkg.ErrorTypeUnauthenticated:
		return http.StatusUnauthorized
	case pkg.ErrorTypeForbidden:
		return http.StatusForbidden
	case pkg.ErrorTypeNotFound:
		return http.StatusNotFound
	default:
		slog.Error("unknown error type in toHttpStatusCode", "type", eType)
		return http.StatusInternalServerError
	}
}
