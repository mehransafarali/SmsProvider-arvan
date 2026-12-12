package repository

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"SmsProvider-arvan/entity"
)

type OutboxRepository struct {
	db *sql.DB
}

func NewOutboxRepository(db *sql.DB) *OutboxRepository {
	return &OutboxRepository{
		db: db,
	}
}

func (r *OutboxRepository) ClaimPending(ctx context.Context, priority entity.MessagePriority, limit int, workerID string, leaseDuration time.Duration) ([]entity.OutboxMessage, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("begin transaction: %w", err)
	}
	defer tx.Rollback()

	rows, err := tx.QueryContext(ctx, `
		SELECT id
		FROM message_outbox
		WHERE priority = ?
		  AND processed_at IS NULL
		  AND (
		      locked_until IS NULL
		      OR locked_until <= NOW(6)
		  )
		ORDER BY id
		LIMIT ?
		FOR UPDATE SKIP LOCKED
	`, priority, limit)
	if err != nil {
		return nil, fmt.Errorf("select pending outbox records: %w", err)
	}

	var ids []uint64

	for rows.Next() {
		var id uint64

		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return nil, fmt.Errorf("scan outbox ID: %w", err)
		}

		ids = append(ids, id)
	}

	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, fmt.Errorf("iterate outbox records: %w", err)
	}

	if err := rows.Close(); err != nil {
		return nil, fmt.Errorf("close outbox rows: %w", err)
	}

	if len(ids) == 0 {
		if err := tx.Commit(); err != nil {
			return nil, fmt.Errorf("commit empty claim transaction: %w", err)
		}

		return []entity.OutboxMessage{}, nil
	}

	placeholders := make([]string, len(ids))
	updateArgs := make([]any, 0, len(ids)+2)

	updateArgs = append(
		updateArgs,
		workerID,
		leaseDuration.Microseconds(),
	)

	for index, id := range ids {
		placeholders[index] = "?"
		updateArgs = append(updateArgs, id)
	}

	updateQuery := fmt.Sprintf(`
		UPDATE message_outbox
		SET locked_by = ?,
		    locked_until = DATE_ADD(
		        NOW(6),
		        INTERVAL ? MICROSECOND
		    )
		WHERE id IN (%s)
		  AND processed_at IS NULL
	`, strings.Join(placeholders, ","))

	if _, err := tx.ExecContext(
		ctx,
		updateQuery,
		updateArgs...,
	); err != nil {
		return nil, fmt.Errorf("claim outbox records: %w", err)
	}

	selectArgs := make([]any, 0, len(ids)+1)
	selectArgs = append(selectArgs, workerID)

	for _, id := range ids {
		selectArgs = append(selectArgs, id)
	}

	selectQuery := fmt.Sprintf(`
		SELECT
			o.id,
			o.message_id,
			o.priority,
			o.created_at,

			m.id,
			m.user_id,
			m.sender,
			m.recipient,
			m.body,
			m.priority,
			m.status,
			m.created_at,
			m.sla_deadline_at,
			m.operator_accepted_at
		FROM message_outbox o
		INNER JOIN messages m ON m.id = o.message_id
		WHERE o.locked_by = ?
		  AND o.id IN (%s)
		ORDER BY o.id
	`, strings.Join(placeholders, ","))

	result, err := tx.QueryContext(
		ctx,
		selectQuery,
		selectArgs...,
	)
	if err != nil {
		return nil, fmt.Errorf("load claimed outbox records: %w", err)
	}

	var outboxMessages []entity.OutboxMessage

	for result.Next() {
		var outbox entity.OutboxMessage
		var message entity.Message

		var outboxPriority string
		var messagePriority string
		var messageStatus string

		var slaDeadlineAt sql.NullTime
		var operatorAcceptedAt sql.NullTime

		if err := result.Scan(
			&outbox.ID,
			&outbox.MessageID,
			&outboxPriority,
			&outbox.CreatedAt,

			&message.ID,
			&message.UserID,
			&message.Sender,
			&message.Recipient,
			&message.Body,
			&messagePriority,
			&messageStatus,
			&message.CreatedAt,
			&slaDeadlineAt,
			&operatorAcceptedAt,
		); err != nil {
			result.Close()
			return nil, fmt.Errorf("scan claimed outbox record: %w", err)
		}

		outbox.Priority = entity.MessagePriority(outboxPriority)

		message.Priority = entity.MessagePriority(messagePriority)
		message.Status = entity.MessageStatus(messageStatus)

		if slaDeadlineAt.Valid {
			value := slaDeadlineAt.Time
			message.SLADeadlineAt = &value
		}

		if operatorAcceptedAt.Valid {
			value := operatorAcceptedAt.Time
			message.OperatorAcceptedAt = &value
		}

		outbox.Message = message
		outboxMessages = append(outboxMessages, outbox)
	}

	if err := result.Err(); err != nil {
		result.Close()
		return nil, fmt.Errorf("iterate claimed outbox records: %w", err)
	}

	if err := result.Close(); err != nil {
		return nil, fmt.Errorf("close claimed outbox rows: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("commit claim transaction: %w", err)
	}

	return outboxMessages, nil
}

func (r *OutboxRepository) CompleteProcessing(ctx context.Context, outboxID uint64, messageID string, workerID string, acceptedAt time.Time) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin completion transaction: %w", err)
	}
	defer tx.Rollback()

	// Step 1: Mark message as sent.
	messageResult, err := tx.ExecContext(ctx, `
        UPDATE messages
        SET
            status = 'sent',
            operator_accepted_at = ?
        WHERE id = ?
          AND status = 'queued'
    `, acceptedAt, messageID)
	if err != nil {
		return fmt.Errorf("mark message as sent: %w", err)
	}

	affected, err := messageResult.RowsAffected()
	if err != nil {
		return fmt.Errorf("get message affected rows: %w", err)
	}

	if affected == 0 {
		return fmt.Errorf(
			"message %s was not found or is not queued",
			messageID,
		)
	}

	// Step 2: Mark outbox as processed.
	outboxResult, err := tx.ExecContext(ctx, `
        UPDATE message_outbox
        SET
            processed_at = NOW(6),
            locked_by = NULL,
            locked_until = NULL
        WHERE id = ?
          AND message_id = ?
          AND locked_by = ?
          AND processed_at IS NULL
    `, outboxID, messageID, workerID)
	if err != nil {
		return fmt.Errorf("mark outbox as processed: %w", err)
	}

	affected, err = outboxResult.RowsAffected()
	if err != nil {
		return fmt.Errorf("get outbox affected rows: %w", err)
	}

	if affected == 0 {
		return entity.ErrOutboxClaimNotOwned
	}

	return tx.Commit()
}

func (r *OutboxRepository) ReleaseClaim(ctx context.Context, outboxID uint64, workerID string) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE message_outbox
		SET locked_by = NULL,
		    locked_until = NULL
		WHERE id = ?
		  AND locked_by = ?
		  AND processed_at IS NULL
	`, outboxID, workerID)
	if err != nil {
		return fmt.Errorf("release outbox claim: %w", err)
	}

	return nil
}
