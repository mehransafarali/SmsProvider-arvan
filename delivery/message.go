package delivery

import (
	"context"
	"errors"
	"net/http"
	"time"

	"SmsProvider-arvan/entity"
	"SmsProvider-arvan/interaction"

	"github.com/labstack/echo/v4"
)

type MessageHandler struct {
	messageInteraction *interaction.MessageInteraction
}

func NewMessageHandler(messageInteraction *interaction.MessageInteraction) *MessageHandler {
	return &MessageHandler{
		messageInteraction: messageInteraction,
	}
}

type sendMessageRequest struct {
	UserID    string `json:"user_id"`
	Sender    string `json:"sender"`
	Recipient string `json:"recipient"`
	Body      string `json:"body"`
	Priority  string `json:"priority"`
}

func (h *MessageHandler) Send(c echo.Context) error {
	var request sendMessageRequest
	if err := c.Bind(&request); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "invalid request body",
		})
	}

	ctx, cancel := context.WithTimeout(c.Request().Context(), 3*time.Second)
	defer cancel()

	message := entity.NewMessage{
		UserID:    request.UserID,
		Sender:    request.Sender,
		Recipient: request.Recipient,
		Body:      request.Body,
		Priority:  entity.MessagePriority(request.Priority),
	}

	err := h.messageInteraction.Queue(ctx, message)
	switch {
	case errors.Is(err, interaction.ErrUserIDRequired),
		errors.Is(err, interaction.ErrSenderRequired),
		errors.Is(err, interaction.ErrRecipientRequired),
		errors.Is(err, interaction.ErrMessageBodyRequired),
		errors.Is(err, interaction.ErrInvalidPriority):
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": err.Error(),
		})

	case errors.Is(err, entity.ErrInsufficientCredits):
		return c.JSON(http.StatusConflict, map[string]string{
			"error": "insufficient credits",
		})

	case err != nil:
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "could not queue message",
		})
	}

	return c.JSON(http.StatusAccepted, map[string]string{
		"status": "queued",
	})
}
