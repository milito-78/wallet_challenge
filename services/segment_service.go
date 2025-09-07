package services

import (
	"context"
	"fmt"
	"time"

	"github.com/milito-78/wallet_challenge/errors"

	"github.com/redis/go-redis/v9"
)

type SegmentCounterService struct {
	rdb *redis.Client
}

func NewSegmentCounterService(rdb *redis.Client) *SegmentCounterService {
	return &SegmentCounterService{rdb: rdb}
}

func (s SegmentCounterService) GetTrackingNumber(ctx context.Context, segment string) (string, error) {
	// فقط شمارنده از Redis
	counter, err := s.rdb.Incr(ctx, "tracking:counter:"+segment).Result()
	if err != nil {
		return "", errors.NewInternalError(err)
	}

	nano := time.Now().UnixNano()

	tracking := fmt.Sprintf("%d-%d", nano, counter)

	return tracking, nil
}
