package interaction

import (
	"context"
	"errors"
	"strings"
	"time"

	"SmsProvider-arvan/entity"
)

var (
	ErrSenderRequired      = errors.New("sender is required")
	ErrRecipientRequired   = errors.New("recipient is required")
	ErrMessageBodyRequired = errors.New("message body is required")
	ErrInvalidPriority     = errors.New("priority must be normal or express")
)

type MessageRepository interface {
	Queue(ctx context.Context, message entity.NewMessage) error
}

type MessageInteraction struct {
	messages           MessageRepository
	expressSLADuration time.Duration
}

func NewMessageInteraction(messages MessageRepository, expressSLADuration time.Duration) *MessageInteraction {
	return &MessageInteraction{
		messages:           messages,
		expressSLADuration: expressSLADuration,
	}
}

func (i *MessageInteraction) Queue(ctx context.Context, message entity.NewMessage) error {
	message.UserID = strings.TrimSpace(message.UserID)
	message.Sender = strings.TrimSpace(message.Sender)
	message.Recipient = strings.TrimSpace(message.Recipient)
	message.Priority = entity.MessagePriority(strings.ToLower(strings.TrimSpace(string(message.Priority))))

	if message.UserID == "" {
		return ErrUserIDRequired
	}

	if message.Sender == "" {
		return ErrSenderRequired
	}

	if message.Recipient == "" {
		return ErrRecipientRequired
	}

	if strings.TrimSpace(message.Body) == "" {
		return ErrMessageBodyRequired
	}

	if message.Priority == "" {
		message.Priority = entity.MessagePriorityNormal
	}

	if message.Priority != entity.MessagePriorityNormal &&
		message.Priority != entity.MessagePriorityExpress {
		return ErrInvalidPriority
	}

	if message.Priority == entity.MessagePriorityExpress {
		deadline := time.Now().Add(i.expressSLADuration)
		message.SLADeadlineAt = &deadline
	} else {
		message.SLADeadlineAt = nil
	}

	return i.messages.Queue(ctx, message)
}
