package repository

import (
	"context"
	"database/sql"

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
		VALUES (UUID(), ?, ?, ?, ?, ?, 'queued', ?)
	`,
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

	return tx.Commit()
}
