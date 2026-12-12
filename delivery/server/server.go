package server

import (
	"SmsProvider-arvan/monitoring"
	"SmsProvider-arvan/repository/mysql"
	"context"
	"database/sql"
	"time"

	"SmsProvider-arvan/config"
	"SmsProvider-arvan/delivery"
	"SmsProvider-arvan/interaction"
	"SmsProvider-arvan/repository"
	"SmsProvider-arvan/worker"

	"github.com/labstack/echo/v4"
)

func New(
	db *sql.DB,
	expressSLADuration time.Duration,
	workerConfig config.WorkerConfig,
) (*echo.Echo, error) {
	e := echo.New()

	metrics := monitoring.New()

	healthChecker := mysql.NewHealthChecker(db)
	healthHandler := delivery.NewHealthHandler(healthChecker)

	balanceRepository := repository.NewBalanceRepository(db)
	messageRepository := repository.NewMessageRepository(db)
	processorPool, err := worker.NewProcessor(db, workerConfig, metrics)
	if err != nil {
		return nil, err
	}

	ctx, cancel := context.WithCancel(context.Background())

	go func() {
		_ = processorPool.Start(ctx)
	}()

	e.Server.RegisterOnShutdown(cancel)

	balanceInteraction := interaction.NewBalanceInteraction(balanceRepository)
	messageInteraction := interaction.NewMessageInteraction(messageRepository, expressSLADuration)

	balanceHandler := delivery.NewBalanceHandler(balanceInteraction)
	messageHandler := delivery.NewMessageHandler(messageInteraction)

	e.POST("/balances/top-up", balanceHandler.TopUp)
	e.POST("/message", messageHandler.Send)
	e.GET("/messages", messageHandler.List)

	e.GET("/health/live", healthHandler.Live)
	e.GET("/health/ready", healthHandler.Ready)
	e.Use(metrics.Middleware)
	e.GET("/metrics", metrics.Handler)

	return e, nil
}
