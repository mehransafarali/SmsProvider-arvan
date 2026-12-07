package worker

import (
	"context"
	"errors"

	"SmsProvider-arvan/entity"
)

var (
	ErrInvalidWorkerConfig = errors.New(
		"worker count and queue size must be positive",
	)
	ErrInvalidPriority = errors.New("invalid message priority")
)

type MessageHandler func(entity.NewMessage)

type Pool struct {
	expressJobs chan entity.NewMessage
	normalJobs  chan entity.NewMessage

	expressWorkerCount int
	normalWorkerCount  int

	handler MessageHandler
}

func NewPool(
	expressWorkerCount int,
	normalWorkerCount int,
	expressQueueSize int,
	normalQueueSize int,
	handler MessageHandler,
) (*Pool, error) {
	if expressWorkerCount <= 0 ||
		normalWorkerCount <= 0 ||
		expressQueueSize <= 0 ||
		normalQueueSize <= 0 ||
		handler == nil {
		return nil, ErrInvalidWorkerConfig
	}

	return &Pool{
		expressJobs:        make(chan entity.NewMessage, expressQueueSize),
		normalJobs:         make(chan entity.NewMessage, normalQueueSize),
		expressWorkerCount: expressWorkerCount,
		normalWorkerCount:  normalWorkerCount,
		handler:            handler,
	}, nil
}

func (p *Pool) Start() {
	p.startWorkers(p.expressJobs, p.expressWorkerCount)
	p.startWorkers(p.normalJobs, p.normalWorkerCount)
}

func (p *Pool) startWorkers(
	jobs <-chan entity.NewMessage,
	count int,
) {
	for i := 0; i < count; i++ {
		go func() {
			for message := range jobs {
				p.handler(message)
			}
		}()
	}
}

func (p *Pool) Submit(
	ctx context.Context,
	message entity.NewMessage,
) error {
	switch message.Priority {
	case entity.MessagePriorityExpress:
		select {
		case p.expressJobs <- message:
			return nil
		case <-ctx.Done():
			return ctx.Err()
		}

	case entity.MessagePriorityNormal:
		select {
		case p.normalJobs <- message:
			return nil
		case <-ctx.Done():
			return ctx.Err()
		}

	default:
		return ErrInvalidPriority
	}
}
