package resources

import (
	"fmt"
	"time"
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
	Page       uint64 `json:"page"`
	PerPage    uint64 `json:"per_page"`
	NextPage   bool   `json:"next_page"`
	Count      int    `json:"count"`
	TotalCount int    `json:"total_count,omitempty"`
}

type Response[T any] struct {
	BaseResponse
	Data T `json:"data"`
}

type BaseResponse struct {
	Message string `json:"message"`
	Success bool   `json:"success"`
}

type ErrorDataResponse[T any] struct {
	Response[T]
	Error []string `json:"errors"`
}

type ErrorResponse struct {
	BaseResponse
	Error []string `json:"errors"`
}

type ValidationErrorResponse struct {
	ErrorResponse
	Bags map[string]string `json:"bags"`
}

type PaginateResponse[T any] struct {
	Response[T]
	Paginate MetaData `json:"meta"`
}

func NewResponse[T any](message string, success bool, data T) Response[T] {
	return Response[T]{
		Data: data,
		BaseResponse: BaseResponse{
			Message: message,
			Success: success,
		},
	}
}

func NewSuccess[T any](message string, data T) Response[T] {
	return Response[T]{
		Data: data,
		BaseResponse: BaseResponse{
			Message: message,
			Success: true,
		},
	}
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

func NewErrorData[T any](message string, data T, errors ...string) ErrorDataResponse[T] {
	return ErrorDataResponse[T]{
		Response: Response[T]{
			BaseResponse: BaseResponse{
				Message: message,
				Success: false,
			},
			Data: data,
		},
		Error: errors,
	}
}

func NewValidationError(bags map[string]string, errors ...string) ValidationErrorResponse {
	return ValidationErrorResponse{
		ErrorResponse: ErrorResponse{
			BaseResponse: BaseResponse{
				Message: "Validation Error",
				Success: false,
			},
			Error: errors,
		},
		Bags: bags,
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

func NewPaginateResponse[T any](message string, data T, metadata MetaData) PaginateResponse[T] {
	return PaginateResponse[T]{
		Response: NewResponse[T](message, true, data),
		Paginate: metadata,
	}
}
