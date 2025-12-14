package subscriptions

import (
	"log/slog"

	"subscription-service/internal/storage/subscriptions"

	"github.com/labstack/echo/v4"
)

func (h *Handlers) ListSubscriptions(c echo.Context) error {
	ctx := c.Request().Context()
	logger := h.log

	var request ListSubscriptionsRequest
	err := c.Bind(&request)
	if err != nil {
		logger.ErrorContext(ctx, "error binding request", slog.String("error", err.Error()))
		return echo.ErrBadRequest.SetInternal(err)
	}

	err = c.Validate(request)
	if err != nil {
		logger.ErrorContext(ctx, "error validating request", slog.String("error", err.Error()))
		return echo.ErrBadRequest.SetInternal(err)
	}

	if request.Limit == 0 {
		request.Limit = 50
	}

	req := subscriptions.ListRequest{
		UserID:      request.UserID,
		ServiceName: request.ServiceName,
		Limit:       request.Limit,
		Offset:      request.Offset,
	}

	subscriptions, total, err := h.subscriptionRepo.List(ctx, req)
	if err != nil {
		logger.ErrorContext(ctx, "error listing subscriptions", slog.String("error", err.Error()))
		return echo.ErrInternalServerError.SetInternal(err)
	}

	response := ListSubscriptionsResponse{
		Subscriptions: make([]SubscriptionResponse, 0, len(subscriptions)),
		Total:         int(total),
		Limit:         request.Limit,
		Offset:        request.Offset,
	}

	for _, sub := range subscriptions {
		response.Subscriptions = append(response.Subscriptions, entityToResponse(sub))
	}

	logger.InfoContext(ctx, "Subscriptions listed", slog.Int("count", len(subscriptions)), slog.Int64("total", total))
	return c.JSON(200, response)
}
