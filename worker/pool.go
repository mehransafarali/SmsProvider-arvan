package worker

import (
	"SmsProvider-arvan/monitoring"
	"context"
	"errors"
	"fmt"
	"log"
	"sync"
	"time"

	"SmsProvider-arvan/entity"
)

var (
	ErrInvalidWorkerConfig = errors.New("worker count and queue size must be positive")
	ErrInvalidOutboxConfig = errors.New("outbox configuration is invalid")
	ErrInvalidWorkerID     = errors.New("worker ID is required")
	ErrPoolAlreadyStarted  = errors.New("worker pool already started")
)

type MessageHandler func(ctx context.Context, message entity.OutboxMessage) error

type PoolConfig struct {
	ExpressWorkerCount int
	NormalWorkerCount  int
	ExpressQueueSize   int
	NormalQueueSize    int
	BatchSize          int
	PollInterval       time.Duration
	LeaseDuration      time.Duration
	WorkerID           string
}

type Pool struct {
	expressJobs chan entity.OutboxMessage
	normalJobs  chan entity.OutboxMessage
	config      PoolConfig
	handler     MessageHandler
	outbox      OutboxSource
	startOnce   sync.Once
	wg          sync.WaitGroup
	metrics     *monitoring.Metrics
}

func NewPool(config PoolConfig, outbox OutboxSource, handler MessageHandler, metrics *monitoring.Metrics) (*Pool, error) {
	if config.ExpressWorkerCount <= 0 || config.NormalWorkerCount <= 0 || config.ExpressQueueSize <= 0 || config.NormalQueueSize <= 0 {
		return nil, ErrInvalidWorkerConfig
	}

	if config.BatchSize <= 0 || config.PollInterval <= 0 || config.LeaseDuration <= 0 {
		return nil, ErrInvalidOutboxConfig
	}

	if config.WorkerID == "" {
		return nil, ErrInvalidWorkerID
	}

	if outbox == nil || handler == nil {
		return nil, ErrInvalidWorkerConfig
	}

	if metrics == nil {
		return nil, errors.New("metrics is required")
	}

	return &Pool{
		expressJobs: make(chan entity.OutboxMessage, config.ExpressQueueSize),
		normalJobs:  make(chan entity.OutboxMessage, config.NormalQueueSize),
		config:      config,
		outbox:      outbox,
		handler:     handler,
		metrics:     metrics,
	}, nil
}

func (p *Pool) Start(ctx context.Context) error {
	started := false

	p.startOnce.Do(func() {
		started = true

		p.startWorkers(ctx, p.expressJobs, p.config.ExpressWorkerCount)
		p.startWorkers(ctx, p.normalJobs, p.config.NormalWorkerCount)

		p.wg.Add(1)
		go p.poll(ctx)
	})

	if !started {
		return ErrPoolAlreadyStarted
	}

	<-ctx.Done()
	p.wg.Wait()

	return nil
}

func (p *Pool) startWorkers(ctx context.Context, jobs <-chan entity.OutboxMessage, count int) {
	for i := 0; i < count; i++ {
		p.wg.Add(1)

		go func() {
			defer p.wg.Done()

			for {
				select {
				case <-ctx.Done():
					return
				case message := <-jobs:
					if err := p.process(ctx, message); err != nil {
						log.Printf("process outbox message %d: %v", message.ID, err)
					}
				}
			}
		}()
	}
}

func (p *Pool) poll(ctx context.Context) {
	defer p.wg.Done()

	ticker := time.NewTicker(p.config.PollInterval)
	defer ticker.Stop()

	p.pollPending(ctx)

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			p.pollPending(ctx)
		}
	}
}

func (p *Pool) pollPending(ctx context.Context) {
	p.pollPriority(ctx, entity.MessagePriorityExpress, p.expressJobs)

	if ctx.Err() != nil {
		return
	}

	p.pollPriority(ctx, entity.MessagePriorityNormal, p.normalJobs)
}

func (p *Pool) pollPriority(ctx context.Context, priority entity.MessagePriority, jobs chan entity.OutboxMessage) {
	available := cap(jobs) - len(jobs)
	if available <= 0 {
		return
	}

	limit := p.config.BatchSize
	if limit > available {
		limit = available
	}

	messages, err := p.outbox.ClaimPending(ctx, priority, limit, p.config.WorkerID, p.config.LeaseDuration)
	if err != nil {
		if ctx.Err() == nil {
			log.Printf("claim %s outbox messages: %v", priority, err)
		}
		return
	}

	for index, message := range messages {
		if ctx.Err() != nil {
			p.releaseRemaining(messages[index:])
			return
		}

		select {
		case jobs <- message:
		case <-ctx.Done():
			p.releaseRemaining(messages[index:])
			return
		}
	}
}

func (p *Pool) process(ctx context.Context, message entity.OutboxMessage) error {
	if err := p.handler(ctx, message); err != nil {
		releaseErr := p.releaseClaim(message)

		if releaseErr != nil {
			return fmt.Errorf("handle message: %w; release claim: %v", err, releaseErr)
		}

		return fmt.Errorf("handle message: %w", err)
	}

	acceptedAt := time.Now()
	if err := p.outbox.CompleteProcessing(ctx, message.ID, message.Message.ID, p.config.WorkerID, acceptedAt); err != nil {
		releaseErr := p.releaseClaim(message)

		if releaseErr != nil {
			return fmt.Errorf("complete processing: %w; release claim: %v", err, releaseErr)
		}

		return fmt.Errorf("complete processing: %w", err)
	}

	p.metrics.ObserveOperatorAcceptance(
		string(message.Message.Priority),
		acceptedAt.Sub(message.Message.CreatedAt),
	)

	if message.Message.Priority == entity.MessagePriorityExpress &&
		message.Message.SLADeadlineAt != nil &&
		acceptedAt.After(*message.Message.SLADeadlineAt) {
		p.metrics.IncExpressSLABreach()
	}

	return nil
}

func (p *Pool) releaseRemaining(messages []entity.OutboxMessage) {
	for _, message := range messages {
		if err := p.releaseClaim(message); err != nil {
			log.Printf("release outbox claim %d: %v", message.ID, err)
		}
	}
}

func (p *Pool) releaseClaim(message entity.OutboxMessage) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := p.outbox.ReleaseClaim(ctx, message.ID, p.config.WorkerID); err != nil {
		return fmt.Errorf("release outbox claim %d: %w", message.ID, err)
	}

	return nil
}
