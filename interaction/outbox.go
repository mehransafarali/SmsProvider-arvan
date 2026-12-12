package interaction

import (
	"context"
	"errors"
	"fmt"
	"time"

	"SmsProvider-arvan/entity"
)

var (
	ErrInvalidOutboxID       = errors.New("outbox ID must be greater than zero")
	ErrInvalidOutboxLimit    = errors.New("outbox limit must be greater than zero")
	ErrInvalidOutboxWorkerID = errors.New("outbox worker ID is required")
	ErrInvalidOutboxLease    = errors.New("outbox lease duration must be greater than zero")
	ErrInvalidOutboxPriority = errors.New("invalid outbox priority")
)

type OutboxRepository interface {
	ClaimPending(ctx context.Context, priority entity.MessagePriority, limit int, workerID string, leaseDuration time.Duration) ([]entity.OutboxMessage, error)
	ReleaseClaim(ctx context.Context, outboxID uint64, workerID string) error
	CompleteProcessing(ctx context.Context, outboxID uint64, messageID string, workerID string, acceptedAt time.Time) error
}

type OutboxInteraction struct {
	outbox OutboxRepository
}

func NewOutboxInteraction(
	outbox OutboxRepository,
) *OutboxInteraction {
	return &OutboxInteraction{
		outbox: outbox,
	}
}

func (i *OutboxInteraction) ClaimPending(ctx context.Context, priority entity.MessagePriority, limit int, workerID string, leaseDuration time.Duration,
) ([]entity.OutboxMessage, error) {
	if priority != entity.MessagePriorityNormal &&
		priority != entity.MessagePriorityExpress {
		return nil, ErrInvalidOutboxPriority
	}

	if limit <= 0 {
		return nil, ErrInvalidOutboxLimit
	}

	if workerID == "" {
		return nil, ErrInvalidOutboxWorkerID
	}

	if leaseDuration <= 0 {
		return nil, ErrInvalidOutboxLease
	}

	messages, err := i.outbox.ClaimPending(
		ctx,
		priority,
		limit,
		workerID,
		leaseDuration,
	)
	if err != nil {
		return nil, fmt.Errorf(
			"claim pending outbox messages: %w",
			err,
		)
	}

	return messages, nil
}

func (i *OutboxInteraction) ReleaseClaim(ctx context.Context, outboxID uint64, workerID string,
) error {
	if outboxID == 0 {
		return ErrInvalidOutboxID
	}

	if workerID == "" {
		return ErrInvalidOutboxWorkerID
	}

	if err := i.outbox.ReleaseClaim(
		ctx,
		outboxID,
		workerID,
	); err != nil {
		return fmt.Errorf(
			"release outbox claim: %w",
			err,
		)
	}

	return nil
}

func (i *OutboxInteraction) CompleteProcessing(ctx context.Context, outboxID uint64, messageID string, workerID string, acceptedAt time.Time) error {
	if outboxID == 0 {
		return ErrInvalidOutboxID
	}

	if messageID == "" {
		return errors.New("message ID is required")
	}

	if workerID == "" {
		return ErrInvalidOutboxWorkerID
	}

	if err := i.outbox.CompleteProcessing(ctx, outboxID, messageID, workerID, acceptedAt); err != nil {
		return fmt.Errorf("complete outbox processing: %w", err)
	}

	return nil
}
