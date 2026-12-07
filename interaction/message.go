package interaction

import (
	"context"
	"errors"
	"strings"
	"time"

	"SmsProvider-arvan/entity"
)

const (
	defaultMessageReportLimit = 20
	maxMessageReportLimit     = 100
)

var (
	ErrSenderRequired      = errors.New("sender is required")
	ErrRecipientRequired   = errors.New("recipient is required")
	ErrMessageBodyRequired = errors.New("message body is required")
	ErrInvalidPriority     = errors.New("priority must be normal or express")
	ErrInvalidReportLimit  = errors.New("limit must be between 1 and 100")
	ErrInvalidReportOffset = errors.New("offset must be greater than or equal to zero")
)

type MessageRepository interface {
	Queue(ctx context.Context, message entity.NewMessage) error
	ListByUserID(ctx context.Context, userID string, limit int, offset int) ([]entity.Message, error)
}

type MessageDispatcher interface {
	Submit(ctx context.Context, message entity.NewMessage) error
}

type MessageInteraction struct {
	messages           MessageRepository
	dispatcher         MessageDispatcher
	expressSLADuration time.Duration
}

func NewMessageInteraction(
	messages MessageRepository,
	dispatcher MessageDispatcher,
	expressSLADuration time.Duration,
) *MessageInteraction {
	return &MessageInteraction{
		messages:           messages,
		dispatcher:         dispatcher,
		expressSLADuration: expressSLADuration,
	}
}

func (i *MessageInteraction) Queue(
	ctx context.Context,
	message entity.NewMessage,
) error {
	message.UserID = strings.TrimSpace(message.UserID)
	message.Sender = strings.TrimSpace(message.Sender)
	message.Recipient = strings.TrimSpace(message.Recipient)
	message.Priority = entity.MessagePriority(
		strings.ToLower(strings.TrimSpace(string(message.Priority))),
	)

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

	// ابتدا پیام را در دیتابیس ذخیره می‌کنیم.
	if err := i.messages.Queue(ctx, message); err != nil {
		return err
	}

	// سپس پیام را برای پردازش به Worker Pool تحویل می‌دهیم.
	return i.dispatcher.Submit(ctx, message)
}

func (i *MessageInteraction) ListByUserID(
	ctx context.Context,
	userID string,
	limit int,
	offset int,
) ([]entity.Message, error) {
	userID = strings.TrimSpace(userID)

	if userID == "" {
		return nil, ErrUserIDRequired
	}

	if limit == 0 {
		limit = defaultMessageReportLimit
	}

	if limit < 1 || limit > maxMessageReportLimit {
		return nil, ErrInvalidReportLimit
	}

	if offset < 0 {
		return nil, ErrInvalidReportOffset
	}

	return i.messages.ListByUserID(ctx, userID, limit, offset)
}
