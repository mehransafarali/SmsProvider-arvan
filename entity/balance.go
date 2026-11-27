package entity

type Balance struct {
	UserID  string
	Credits int64
}

type BalanceTopUp struct {
	UserID  string
	Credits int64
}
