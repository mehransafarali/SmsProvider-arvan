package worker

import (
	"context"
	"errors"

	"SmsProvider-arvan/entity"
)

var ErrInvalidWorkerConfig = errors.New(
	"worker count and queue size must be positive",
)

type MessageHandler func(entity.NewMessage)

type Pool struct {
	jobs        chan entity.NewMessage
	workerCount int
	handler     MessageHandler
}

func NewPool(
	workerCount int,
	queueSize int,
	handler MessageHandler,
) (*Pool, error) {
	if workerCount <= 0 || queueSize <= 0 || handler == nil {
		return nil, ErrInvalidWorkerConfig
	}

	return &Pool{
		jobs:        make(chan entity.NewMessage, queueSize),
		workerCount: workerCount,
		handler:     handler,
	}, nil
}

func (p *Pool) Start() {
	for i := 0; i < p.workerCount; i++ {
		go func() {
			for message := range p.jobs {
				p.handler(message)
			}
		}()
	}
}

func (p *Pool) Submit(
	ctx context.Context,
	message entity.NewMessage,
) error {
	select {
	case p.jobs <- message:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
