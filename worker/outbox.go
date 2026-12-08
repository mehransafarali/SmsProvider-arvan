package worker

import (
	"context"
	"time"

	"SmsProvider-arvan/entity"
)

type OutboxSource interface {
	ClaimPending(
		ctx context.Context,
		priority entity.MessagePriority,
		limit int,
		workerID string,
		leaseDuration time.Duration,
	) ([]entity.OutboxMessage, error)

	MarkAsProcessed(
		ctx context.Context,
		outboxID uint64,
		workerID string,
	) error

	ReleaseClaim(
		ctx context.Context,
		outboxID uint64,
		workerID string,
	) error
}
