package interaction

import (
	"context"
	"errors"
	"strings"
)

var (
	ErrUserIDRequired = errors.New("user_id is required")
	ErrInvalidCredits = errors.New("credits must be greater than zero")
)

type BalanceRepository interface {
	TopUp(ctx context.Context, userID string, credits int64) error
}

type BalanceInteraction struct {
	balances BalanceRepository
}

func NewBalanceInteraction(balances BalanceRepository) *BalanceInteraction {
	return &BalanceInteraction{
		balances: balances,
	}
}

func (i *BalanceInteraction) TopUp(ctx context.Context, userID string, credits int64) error {
	userID = strings.TrimSpace(userID)
	if userID == "" {
		return ErrUserIDRequired
	}

	if credits <= 0 {
		return ErrInvalidCredits
	}

	return i.balances.TopUp(ctx, userID, credits)
}
