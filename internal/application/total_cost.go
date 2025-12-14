package application

import (
	"context"
	"fmt"
	"log/slog"

	"subscription-service/internal/storage/subscriptions"
)

func (a *Application) CalculateTotalCost(ctx context.Context, req subscriptions.TotalCostRequest) (int, error) {
	serviceNameStr := req.ServiceName
	if serviceNameStr == "" {
		serviceNameStr = "all"
	}

	a.log.InfoContext(ctx, "Calculating total cost",
		slog.String("user_id", req.UserID.String()),
		slog.String("service_name", serviceNameStr),
		slog.String("start_date", req.StartDate.Format("01-2006")),
		slog.String("end_date", req.EndDate.Format("01-2006")),
	)

	if req.StartDate.After(req.EndDate) {
		return 0, fmt.Errorf("start_date cannot be after end_date")
	}

	totalCost, err := a.subscriptionRepo.CalculateTotalCost(ctx, req)
	if err != nil {
		a.log.ErrorContext(ctx, "Error calculating total cost", slog.String("error", err.Error()))
		return 0, fmt.Errorf("error calculating total cost: %w", err)
	}

	a.log.InfoContext(ctx, "Total cost calculated", slog.Int("total_cost", totalCost))
	return totalCost, nil
}
