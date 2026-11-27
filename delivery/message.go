package delivery

import (
	"context"
	"errors"
	"net/http"
	"strconv"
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

type messageResponse struct {
	ID                 string                 `json:"id"`
	UserID             string                 `json:"user_id"`
	Sender             string                 `json:"sender"`
	Recipient          string                 `json:"recipient"`
	Body               string                 `json:"body"`
	Priority           entity.MessagePriority `json:"priority"`
	Status             entity.MessageStatus   `json:"status"`
	CreatedAt          time.Time              `json:"created_at"`
	SLADeadlineAt      *time.Time             `json:"sla_deadline_at,omitempty"`
	OperatorAcceptedAt *time.Time             `json:"operator_accepted_at,omitempty"`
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

func (h *MessageHandler) List(c echo.Context) error {
	limit, err := optionalQueryInt(c, "limit")
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "limit must be a number",
		})
	}

	offset, err := optionalQueryInt(c, "offset")
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "offset must be a number",
		})
	}

	ctx, cancel := context.WithTimeout(c.Request().Context(), 3*time.Second)
	defer cancel()

	messages, err := h.messageInteraction.ListByUserID(
		ctx,
		c.QueryParam("user_id"),
		limit,
		offset,
	)
	switch {
	case errors.Is(err, interaction.ErrUserIDRequired),
		errors.Is(err, interaction.ErrInvalidReportLimit),
		errors.Is(err, interaction.ErrInvalidReportOffset):
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": err.Error(),
		})

	case err != nil:
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "could not get messages",
		})
	}

	response := make([]messageResponse, 0, len(messages))
	for _, message := range messages {
		response = append(response, messageResponse{
			ID:                 message.ID,
			UserID:             message.UserID,
			Sender:             message.Sender,
			Recipient:          message.Recipient,
			Body:               message.Body,
			Priority:           message.Priority,
			Status:             message.Status,
			CreatedAt:          message.CreatedAt,
			SLADeadlineAt:      message.SLADeadlineAt,
			OperatorAcceptedAt: message.OperatorAcceptedAt,
		})
	}

	return c.JSON(http.StatusOK, map[string]any{
		"messages": response,
	})
}

func optionalQueryInt(c echo.Context, name string) (int, error) {
	value := c.QueryParam(name)
	if value == "" {
		return 0, nil
	}

	return strconv.Atoi(value)
}
