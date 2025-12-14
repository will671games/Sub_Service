package subscriptions

import (
	"fmt"
	"log/slog"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	slogctx "github.com/veqryn/slog-context"
)

func (h *Handlers) GetSubscription(c echo.Context) error {
	ctx := c.Request().Context()
	logger := h.log

	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		logger.ErrorContext(ctx, "error parsing subscription id", slog.String("error", err.Error()))
		return echo.ErrBadRequest.SetInternal(fmt.Errorf("invalid subscription id: %w", err))
	}

	ctx = slogctx.Append(ctx, slog.String("subscription_id", id.String()))

	subscription, err := h.subscriptionRepo.GetByID(ctx, id)
	if err != nil {
		logger.ErrorContext(ctx, "error getting subscription", slog.String("error", err.Error()))
		if err.Error() == "subscription not found: record not found" {
			return echo.ErrNotFound.SetInternal(err)
		}
		return echo.ErrInternalServerError.SetInternal(err)
	}

	response := entityToResponse(subscription)
	return c.JSON(200, response)
}
