package server

import (
	"SmsProvider-arvan/delivery"
	"SmsProvider-arvan/interaction"
	"SmsProvider-arvan/repository"
	"database/sql"

	"github.com/labstack/echo/v4"
)

func New(db *sql.DB) *echo.Echo {
	e := echo.New()

	balanceRepository := repository.NewBalanceRepository(db)
	balanceInteraction := interaction.NewBalanceInteraction(balanceRepository)
	balanceHandler := delivery.NewBalanceHandler(balanceInteraction)

	e.POST("/balances/top-up", balanceHandler.TopUp)

	return e
}
