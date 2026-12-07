package server

import (
	"SmsProvider-arvan/config"
	"database/sql"
	"time"

	"SmsProvider-arvan/delivery"
	"SmsProvider-arvan/entity"
	"SmsProvider-arvan/interaction"
	"SmsProvider-arvan/repository"
	"SmsProvider-arvan/worker"

	"github.com/labstack/echo/v4"
)

func New(db *sql.DB, expressSLADuration time.Duration, workerConfig config.WorkerConfig) (*echo.Echo, error) {
	e := echo.New()

	// Repositories
	balanceRepository := repository.NewBalanceRepository(db)
	messageRepository := repository.NewMessageRepository(db)

	// Worker Pool
	messagePool, err := worker.NewPool(
		workerConfig.ExpressWorkerCount,
		workerConfig.NormalWorkerCount,
		workerConfig.ExpressQueueSize,
		workerConfig.NormalQueueSize,
		func(message entity.NewMessage) {
			// TODO: Connect SMS provider here.
		},
	)
	if err != nil {
		return nil, err
	}

	messagePool.Start()

	// Interactions
	balanceInteraction := interaction.NewBalanceInteraction(
		balanceRepository,
	)

	messageInteraction := interaction.NewMessageInteraction(
		messageRepository,
		messagePool,
		expressSLADuration,
	)

	// Handlers
	balanceHandler := delivery.NewBalanceHandler(balanceInteraction)
	messageHandler := delivery.NewMessageHandler(messageInteraction)

	// Routes
	e.POST("/balances/top-up", balanceHandler.TopUp)
	e.POST("/message", messageHandler.Send)
	e.GET("/messages", messageHandler.List)

	return e, nil
}
