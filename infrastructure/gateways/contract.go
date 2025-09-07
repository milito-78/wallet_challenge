package gateways

import "github.com/milito-78/wallet_challenge/dto"

type Provider interface {
	GetWithdrawTrackingNumber(data dto.RequestWithdrawDTO) (bankTrackingNumber string, err error)
	Withdraw(data dto.RequestWithdrawDTO) (response *dto.WithdrawResponseDTO, err error)
	InquiryWithdraw(trackingNumber string) (response *dto.WithdrawResponseDTO, err error)
}
