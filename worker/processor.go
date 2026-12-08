package worker

import (
	"SmsProvider-arvan/config"
	"SmsProvider-arvan/entity"
	"SmsProvider-arvan/interaction"
	"SmsProvider-arvan/repository"
	"context"
	"database/sql"
	"log"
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

	messageRepository := repository.NewMessageRepository(db)
	handler := func(
		ctx context.Context,
		item entity.OutboxMessage,
	) error {
		log.Printf(
			"[SMS PROVIDER] Simulated send | MessageID: %s | To: %s | Priority: %s",
			item.Message.ID,
			item.Message.Recipient,
			item.Priority,
		)

		return messageRepository.MarkAsSent(
			ctx,
			item.Message.ID,
		)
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
