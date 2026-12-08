package repository

import (
	"context"
	"database/sql"
	"fmt"

	"SmsProvider-arvan/entity"
)

type MessageRepository struct {
	db *sql.DB
}

func NewMessageRepository(db *sql.DB) *MessageRepository {
	return &MessageRepository{
		db: db,
	}
}

func (r *MessageRepository) Queue(ctx context.Context, message entity.NewMessage) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	result, err := tx.ExecContext(ctx, `
		UPDATE balances
		SET credits = credits - 1
		WHERE user_id = ? AND credits >= 1
	`, message.UserID)
	if err != nil {
		return err
	}

	affectedRows, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if affectedRows == 0 {
		return entity.ErrInsufficientCredits
	}

	var messageID string
	err = tx.QueryRowContext(ctx, `SELECT UUID()`).Scan(&messageID)
	if err != nil {
		return err
	}

	_, err = tx.ExecContext(ctx, `
		INSERT INTO messages (
			id,
			user_id,
			sender,
			recipient,
			body,
			priority,
			status,
			sla_deadline_at
		)
		VALUES (?, ?, ?, ?, ?, ?, 'queued', ?)
	`,
		messageID,
		message.UserID,
		message.Sender,
		message.Recipient,
		message.Body,
		string(message.Priority),
		message.SLADeadlineAt,
	)
	if err != nil {
		return err
	}

	_, err = tx.ExecContext(ctx, `
		INSERT INTO message_outbox (
			message_id,
			priority
		)
		VALUES (?, ?)
	`,
		messageID,
		string(message.Priority),
	)
	if err != nil {
		return err
	}

	return tx.Commit()
}

func (r *MessageRepository) ListByUserID(ctx context.Context, userID string, limit int, offset int) ([]entity.Message, error) {
	const query = `
		SELECT
			id,
			user_id,
			sender,
			recipient,
			body,
			priority,
			status,
			created_at,
			sla_deadline_at,
			operator_accepted_at
		FROM messages
		WHERE user_id = ?
		ORDER BY created_at DESC
		LIMIT ? OFFSET ?
	`

	rows, err := r.db.QueryContext(ctx, query, userID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	messages := make([]entity.Message, 0)

	for rows.Next() {
		var message entity.Message
		var priority string
		var status string
		var slaDeadlineAt sql.NullTime
		var operatorAcceptedAt sql.NullTime

		err := rows.Scan(
			&message.ID,
			&message.UserID,
			&message.Sender,
			&message.Recipient,
			&message.Body,
			&priority,
			&status,
			&message.CreatedAt,
			&slaDeadlineAt,
			&operatorAcceptedAt,
		)
		if err != nil {
			return nil, err
		}

		message.Priority = entity.MessagePriority(priority)
		message.Status = entity.MessageStatus(status)

		if slaDeadlineAt.Valid {
			value := slaDeadlineAt.Time
			message.SLADeadlineAt = &value
		}

		if operatorAcceptedAt.Valid {
			value := operatorAcceptedAt.Time
			message.OperatorAcceptedAt = &value
		}

		messages = append(messages, message)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return messages, nil
}

func (r *MessageRepository) MarkAsSent(ctx context.Context, messageID string) error {
	result, err := r.db.ExecContext(ctx, `
        UPDATE messages
        SET
            status = 'sent',
            operator_accepted_at = NOW(6)
        WHERE id = ?
          AND status = 'queued'
    `, messageID)
	if err != nil {
		return err
	}

	affectedRows, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if affectedRows == 0 {
		return fmt.Errorf(
			"message %s was not found or is not queued",
			messageID,
		)
	}

	return nil
}
