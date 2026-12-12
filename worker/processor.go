package worker

import (
	"SmsProvider-arvan/config"
	"SmsProvider-arvan/entity"
	"SmsProvider-arvan/interaction"
	"SmsProvider-arvan/monitoring"
	"SmsProvider-arvan/repository"
	"context"
	"database/sql"
	"log"
)

type Processor struct {
	pool *Pool
}

func NewProcessor(db *sql.DB, cfg config.WorkerConfig, metrics *monitoring.Metrics) (*Processor, error) {
	outboxRepository := repository.NewOutboxRepository(db)
	outboxInteraction := interaction.NewOutboxInteraction(outboxRepository)

	poolConfig := PoolConfig{
		ExpressWorkerCount: cfg.ExpressWorkerCount,
		NormalWorkerCount:  cfg.NormalWorkerCount,
		ExpressQueueSize:   cfg.ExpressQueueSize,
		NormalQueueSize:    cfg.NormalQueueSize,
		BatchSize:          cfg.BatchSize,
		PollInterval:       cfg.PollInterval,
		LeaseDuration:      cfg.LeaseDuration,
		WorkerID:           cfg.WorkerID}

	handler := func(ctx context.Context, item entity.OutboxMessage) error {
		log.Printf(
			"[SMS PROVIDER] Simulated send | MessageID: %s | To: %s | Priority: %s",
			item.Message.ID,
			item.Message.Recipient,
			item.Priority,
		)

		return nil
	}

	pool, err := NewPool(poolConfig, outboxInteraction, handler, metrics)
	if err != nil {
		return nil, err
	}

	return &Processor{pool: pool}, nil
}

func (p *Processor) Start(ctx context.Context) error {
	return p.pool.Start(ctx)
}
