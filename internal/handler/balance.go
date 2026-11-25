package handler

import (
	"context"
	"net/http"
	"strings"
	"time"

	"github.com/labstack/echo/v4"
)

type BalanceStore interface {
	TopUp(ctx context.Context, userID string, credits int64) error
}

type BalanceHandler struct {
	balances BalanceStore
}

func NewBalanceHandler(balances BalanceStore) *BalanceHandler {
	return &BalanceHandler{
		balances: balances,
	}
}

type topUpRequest struct {
	Credits int64 `json:"credits"`
}

func (h *BalanceHandler) TopUp(c echo.Context) error {
	userID := strings.TrimSpace(c.Param("userID"))
	if userID == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "user_id is required",
		})
	}

	var request topUpRequest
	if err := c.Bind(&request); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "invalid request body",
		})
	}

	if request.Credits <= 0 {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "credits must be greater than zero",
		})
	}

	ctx, cancel := context.WithTimeout(c.Request().Context(), 3*time.Second)
	defer cancel()

	if err := h.balances.TopUp(ctx, userID, request.Credits); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "could not update balance",
		})
	}

	return c.NoContent(http.StatusNoContent)
}
