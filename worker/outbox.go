package worker

import (
	"context"
	"time"

	"SmsProvider-arvan/entity"
)

type OutboxSource interface {
	ClaimPending(ctx context.Context, priority entity.MessagePriority, limit int, workerID string, leaseDuration time.Duration) ([]entity.OutboxMessage, error)
	CompleteProcessing(ctx context.Context, outboxID uint64, messageID string, workerID string, acceptedAt time.Time) error
	ReleaseClaim(ctx context.Context, outboxID uint64, workerID string) error
}
