package server

import (
	"SmsProvider-arvan/delivery"
	"SmsProvider-arvan/interaction"
	"SmsProvider-arvan/repository"
	"database/sql"
	"time"

	"github.com/labstack/echo/v4"
)

func New(db *sql.DB, expressSLADuration time.Duration) *echo.Echo {
	e := echo.New()

	//TODO - move repo, interaction and delivery definition to new package
	balanceRepository := repository.NewBalanceRepository(db)
	balanceInteraction := interaction.NewBalanceInteraction(balanceRepository)
	balanceHandler := delivery.NewBalanceHandler(balanceInteraction)

	messageRepository := repository.NewMessageRepository(db)
	messageInteraction := interaction.NewMessageInteraction(messageRepository, expressSLADuration)
	messageHandler := delivery.NewMessageHandler(messageInteraction)

	e.POST("/balances/top-up", balanceHandler.TopUp)
	e.POST("/message", messageHandler.Send)
	e.GET("/messages", messageHandler.List)

	return e
}
