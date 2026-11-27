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

type BalanceHandler struct {
	balanceInteraction *interaction.BalanceInteraction
}

func NewBalanceHandler(balanceInteraction *interaction.BalanceInteraction) *BalanceHandler {
	return &BalanceHandler{
		balanceInteraction: balanceInteraction,
	}
}

type topUpRequest struct {
	UserID  string `json:"user_id"`
	Credits int64  `json:"credits"`
}

func (h *BalanceHandler) TopUp(c echo.Context) error {
	var request topUpRequest
	if err := c.Bind(&request); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "invalid request body",
		})
	}

	ctx, cancel := context.WithTimeout(c.Request().Context(), 3*time.Second)
	defer cancel()

	topUp := entity.BalanceTopUp{
		UserID:  request.UserID,
		Credits: request.Credits,
	}

	err := h.balanceInteraction.TopUp(ctx, topUp)
	if errors.Is(err, interaction.ErrUserIDRequired) {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": err.Error(),
		})
	}

	if errors.Is(err, interaction.ErrInvalidCredits) {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": err.Error(),
		})
	}

	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "could not update balance",
		})
	}

	return c.NoContent(http.StatusNoContent)
}
