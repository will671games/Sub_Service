package subscriptions

import (
	"fmt"
	"log/slog"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	slogctx "github.com/veqryn/slog-context"
)

func (h *Handlers) DeleteSubscription(c echo.Context) error {
	ctx := c.Request().Context()
	logger := h.log

	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		logger.ErrorContext(ctx, "error parsing subscription id", slog.String("error", err.Error()))
		return echo.ErrBadRequest.SetInternal(fmt.Errorf("invalid subscription id: %w", err))
	}

	ctx = slogctx.Append(ctx, slog.String("subscription_id", id.String()))

	err = h.subscriptionRepo.Delete(ctx, id)
	if err != nil {
		logger.ErrorContext(ctx, "error deleting subscription", slog.String("error", err.Error()))
		return echo.ErrInternalServerError.SetInternal(err)
	}

	logger.InfoContext(ctx, "Subscription deleted successfully")
	return c.NoContent(204)
}
