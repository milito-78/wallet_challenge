package messages

type CreditConsume struct {
	TrackingNumber string `json:"tracking_number"`
	Amount         int64  `json:"amount"`
	UserID         int64  `json:"user_id"`
}
