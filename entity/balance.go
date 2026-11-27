package entity

import "errors"

var ErrInsufficientCredits = errors.New("insufficient credits")

type Balance struct {
	UserID  string
	Credits int64
}

type BalanceTopUp struct {
	UserID  string
	Credits int64
}
