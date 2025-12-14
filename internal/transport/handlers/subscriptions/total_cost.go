package subscriptions

import (
	"fmt"
	"log/slog"
	"time"

	"subscription-service/internal/storage/subscriptions"

	"github.com/labstack/echo/v4"
)

func (h *Handlers) GetTotalCost(c echo.Context) error {
	ctx := c.Request().Context()
	logger := h.log

	var request TotalCostRequest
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

	startDate, err := time.Parse("01-2006", request.StartDate)
	if err != nil {
		logger.ErrorContext(ctx, "error parsing start_date", slog.String("error", err.Error()))
		return echo.ErrBadRequest.SetInternal(fmt.Errorf("invalid start_date format, expected MM-YYYY: %w", err))
	}

	endDate, err := time.Parse("01-2006", request.EndDate)
	if err != nil {
		logger.ErrorContext(ctx, "error parsing end_date", slog.String("error", err.Error()))
		return echo.ErrBadRequest.SetInternal(fmt.Errorf("invalid end_date format, expected MM-YYYY: %w", err))
	}

	req := subscriptions.TotalCostRequest{
		UserID:      request.UserID,
		ServiceName: request.ServiceName,
		StartDate:   startDate,
		EndDate:     endDate,
	}

	totalCost, err := h.app.CalculateTotalCost(ctx, req)
	if err != nil {
		logger.ErrorContext(ctx, "error calculating total cost", slog.String("error", err.Error()))
		return echo.ErrInternalServerError.SetInternal(err)
	}

	response := TotalCostResponse{
		TotalCost: totalCost,
	}

	return c.JSON(200, response)
}
