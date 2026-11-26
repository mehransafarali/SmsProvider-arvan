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

	request.UserID = strings.TrimSpace(request.UserID)
	if request.UserID == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "user_id is required",
		})
	}

	if request.Credits <= 0 {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "credits must be greater than zero",
		})
	}

	if request.Credits > 1000000 {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "credits must less than 1000000",
		})
	}

	ctx, cancel := context.WithTimeout(c.Request().Context(), 3*time.Second)
	defer cancel()

	if err := h.balances.TopUp(ctx, request.UserID, request.Credits); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "could not update balance",
		})
	}

	return c.NoContent(http.StatusNoContent)
}
