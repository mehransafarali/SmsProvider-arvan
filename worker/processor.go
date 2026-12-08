package worker

import (
	"SmsProvider-arvan/config"
	"SmsProvider-arvan/entity"
	"SmsProvider-arvan/interaction"
	"SmsProvider-arvan/repository"
	"context"
	"database/sql"
	"errors"
)

type Processor struct {
	pool *Pool
}

func NewProcessor(db *sql.DB, cfg config.WorkerConfig) (*Processor, error) {
	outboxRepository := repository.NewOutboxRepository(db)

	outboxInteraction := interaction.NewOutboxInteraction(
		outboxRepository,
	)

	poolConfig := PoolConfig{
		ExpressWorkerCount: cfg.ExpressWorkerCount,
		NormalWorkerCount:  cfg.NormalWorkerCount,
		ExpressQueueSize:   cfg.ExpressQueueSize,
		NormalQueueSize:    cfg.NormalQueueSize,
		BatchSize:          cfg.BatchSize,
		PollInterval:       cfg.PollInterval,
		LeaseDuration:      cfg.LeaseDuration,
		WorkerID:           cfg.WorkerID,
	}

	handler := func(ctx context.Context, item entity.OutboxMessage) error {
		// TODO: شبیه‌سازی ارسال پیام به اپراتور
		return errors.New("SMS provider is not implemented")
	}

	pool, err := NewPool(
		poolConfig,
		outboxInteraction,
		handler,
	)
	if err != nil {
		return nil, err
	}

	return &Processor{pool: pool}, nil
}

func (p *Processor) Start(ctx context.Context) error {
	return p.pool.Start(ctx)
}
