package domains

import "time"

type WalletEvent struct {
	ID        int64
	WalletID  int64
	EventType string
	EventData []byte
	CreatedAt time.Time
}
