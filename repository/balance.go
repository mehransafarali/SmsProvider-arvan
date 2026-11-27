package repository

import (
	"context"
	"database/sql"

	"SmsProvider-arvan/entity"
)

type BalanceRepository struct {
	db *sql.DB
}

func NewBalanceRepository(db *sql.DB) *BalanceRepository {
	return &BalanceRepository{
		db: db,
	}
}

func (r *BalanceRepository) TopUp(ctx context.Context, topUp entity.BalanceTopUp) error {
	const query = `
		INSERT INTO balances (user_id, credits)
		VALUES (?, ?)
		ON DUPLICATE KEY UPDATE credits = credits + ?
	`

	_, err := r.db.ExecContext(ctx, query, topUp.UserID, topUp.Credits, topUp.Credits)

	return err
}
