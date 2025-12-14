package subscriptions

import (
	"fmt"
	"log/slog"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	slogctx "github.com/veqryn/slog-context"
)

func (h *Handlers) UpdateSubscription(c echo.Context) error {
	ctx := c.Request().Context()
	logger := h.log

	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		logger.ErrorContext(ctx, "error parsing subscription id", slog.String("error", err.Error()))
		return echo.ErrBadRequest.SetInternal(fmt.Errorf("invalid subscription id: %w", err))
	}

	ctx = slogctx.Append(ctx, slog.String("subscription_id", id.String()))

	var request SubscriptionRequest
	err = c.Bind(&request)
	if err != nil {
		logger.ErrorContext(ctx, "error binding request", slog.String("error", err.Error()))
		return echo.ErrBadRequest.SetInternal(err)
	}

	err = c.Validate(request)
	if err != nil {
		logger.ErrorContext(ctx, "error validating request", slog.String("error", err.Error()))
		return echo.ErrBadRequest.SetInternal(err)
	}

	subscription, err := h.subscriptionRepo.GetByID(ctx, id)
	if err != nil {
		logger.ErrorContext(ctx, "error getting subscription", slog.String("error", err.Error()))
		if err.Error() == "subscription not found: record not found" {
			return echo.ErrNotFound.SetInternal(err)
		}
		return echo.ErrInternalServerError.SetInternal(err)
	}

	subscription, err = updateEntityFromRequest(request, subscription)
	if err != nil {
		logger.ErrorContext(ctx, "error parsing dates", slog.String("error", err.Error()))
		return echo.ErrBadRequest.SetInternal(fmt.Errorf("invalid date format, expected MM-YYYY: %w", err))
	}

	subscription, err = h.subscriptionRepo.Update(ctx, subscription)
	if err != nil {
		logger.ErrorContext(ctx, "error updating subscription", slog.String("error", err.Error()))
		return echo.ErrInternalServerError.SetInternal(err)
	}

	logger.InfoContext(ctx, "Subscription updated successfully")

	response := entityToResponse(subscription)
	return c.JSON(200, response)
}
