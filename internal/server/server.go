package server

import (
	"database/sql"

	"SmsProvider-arvan/internal/handler"
	"SmsProvider-arvan/internal/repository"

	"github.com/labstack/echo/v4"
)

func New(db *sql.DB) *echo.Echo {
	e := echo.New()

	balanceRepository := repository.NewBalanceRepository(db)
	balanceHandler := handler.NewBalanceHandler(balanceRepository)

	e.POST("/users/:userID/balance", balanceHandler.TopUp)

	return e
}
