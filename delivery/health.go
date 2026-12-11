package delivery

import (
	"context"
	"net/http"
	"time"

	"github.com/labstack/echo/v4"
)

type ReadinessChecker interface {
	Ready(ctx context.Context) error
}

type HealthHandler struct {
	readinessChecker ReadinessChecker
}

func NewHealthHandler(readinessChecker ReadinessChecker) *HealthHandler {
	return &HealthHandler{
		readinessChecker: readinessChecker,
	}
}

func (h *HealthHandler) Live(c echo.Context) error {
	return c.JSON(http.StatusOK, map[string]string{
		"status": "ok",
	})
}

func (h *HealthHandler) Ready(c echo.Context) error {
	ctx, cancel := context.WithTimeout(c.Request().Context(), 2*time.Second)
	defer cancel()

	if err := h.readinessChecker.Ready(ctx); err != nil {
		return c.JSON(http.StatusServiceUnavailable, map[string]string{
			"status": "not_ready",
		})
	}

	return c.JSON(http.StatusOK, map[string]string{
		"status": "ready",
	})
}
