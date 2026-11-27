package interaction

import (
	"context"
	"errors"
	"strings"

	"SmsProvider-arvan/entity"
)

var (
	ErrUserIDRequired = errors.New("user_id is required")
	ErrInvalidCredits = errors.New("credits must be greater than zero")
)

type BalanceRepository interface {
	TopUp(ctx context.Context, topUp entity.BalanceTopUp) error
}

type BalanceInteraction struct {
	balances BalanceRepository
}

func NewBalanceInteraction(balances BalanceRepository) *BalanceInteraction {
	return &BalanceInteraction{
		balances: balances,
	}
}

func (i *BalanceInteraction) TopUp(ctx context.Context, topUp entity.BalanceTopUp) error {
	topUp.UserID = strings.TrimSpace(topUp.UserID)
	if topUp.UserID == "" {
		return ErrUserIDRequired
	}

	if topUp.Credits <= 0 {
		return ErrInvalidCredits
	}

	if topUp.Credits > 100000000 {
		return ErrInvalidCredits
	}

	return i.balances.TopUp(ctx, topUp)
}
