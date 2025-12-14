package subscriptions

import (
	"fmt"
	"log/slog"

	"subscription-service/internal/entities"

	"github.com/labstack/echo/v4"
	slogctx "github.com/veqryn/slog-context"
)

func (h *Handlers) CreateSubscription(c echo.Context) error {
	ctx := c.Request().Context()
	logger := h.log

	var request SubscriptionRequest

	err := c.Bind(&request)
	if err != nil {
		logger.ErrorContext(ctx, "error binding request", slog.String("error", err.Error()))
		return echo.ErrBadRequest.SetInternal(err)
	}

	ctx = slogctx.Append(ctx, slog.String("user_id", request.UserID.String()))
	ctx = slogctx.Append(ctx, slog.String("service_name", request.ServiceName))

	err = c.Validate(request)
	if err != nil {
		logger.ErrorContext(ctx, "error validating request", slog.String("error", err.Error()))
		return echo.ErrBadRequest.SetInternal(err)
	}

	subscription := entities.NewSubscription()

	subscription, err = requestToEntity(request, subscription)
	if err != nil {
		logger.ErrorContext(ctx, "error parsing dates", slog.String("error", err.Error()))
		return echo.ErrBadRequest.SetInternal(fmt.Errorf("invalid date format, expected MM-YYYY: %w", err))
	}

	subscription, err = h.subscriptionRepo.Create(ctx, subscription)
	if err != nil {
		logger.ErrorContext(ctx, "error creating subscription", slog.String("error", err.Error()))
		return echo.ErrInternalServerError.SetInternal(err)
	}

	ctx = slogctx.Append(ctx, slog.String("subscription_id", subscription.ID.String()))
	logger.InfoContext(ctx, "Subscription created successfully")

	response := entityToResponse(subscription)
	return c.JSON(201, response)
}
