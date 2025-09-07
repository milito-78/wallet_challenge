package gateways

import (
	"errors"
	"fmt"
	"math/rand"
	"time"

	"github.com/milito-78/wallet_challenge/dto"
)

type Titan struct {
	failedResult bool
}

func (t Titan) GetWithdrawTrackingNumber(data dto.RequestWithdrawDTO) (bankTrackingNumber string, err error) {
	return data.IdempotentID, nil
}

func (t Titan) InquiryWithdraw(trackingNumber string) (response *dto.WithdrawResponseDTO, err error) {
	if t.failedResult {
		return nil, errors.New("error is enable, so withdraw failed")
	}

	return &dto.WithdrawResponseDTO{
		RefNumber: fmt.Sprintf("%d-%d", rand.Int(), time.Now().Nanosecond()),
	}, nil
}

func (t Titan) Withdraw(data dto.RequestWithdrawDTO) (response *dto.WithdrawResponseDTO, err error) {
	if t.failedResult {
		return nil, errors.New("error is enable, so withdraw failed")
	}
	return &dto.WithdrawResponseDTO{
		Amount:         data.Amount,
		BankAccount:    data.BankAccount,
		TrackingNumber: data.TrackingNumber,
		RefNumber:      fmt.Sprintf("%d-%d", rand.Int(), time.Now().Nanosecond()),
	}, nil
}

func NewTitan(failedResult bool) *Titan {
	return &Titan{failedResult: failedResult}
}
