package repository

import (
	"context"
	"database/sql"
)

type BalanceRepository struct {
	db *sql.DB
}

func NewBalanceRepository(db *sql.DB) *BalanceRepository {
	return &BalanceRepository{
		db: db,
	}
}

func (r *BalanceRepository) TopUp(ctx context.Context, userID string, credits int64) error {
	const query = `
		INSERT INTO balances (user_id, credits)
		VALUES (?, ?)
		ON DUPLICATE KEY UPDATE credits = credits + ?
	`

	_, err := r.db.ExecContext(ctx, query, userID, credits, credits)
	return err
}
