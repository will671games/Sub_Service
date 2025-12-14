package application

import (
	"context"
	"log/slog"

	"subscription-service/internal/entities"
	"subscription-service/internal/storage/subscriptions"

	"github.com/google/uuid"
	"go.uber.org/fx"
)

const moduleName = "application"

var Module = fx.Module(
	moduleName,
	fx.Provide(
		New,
	),
	fx.Decorate(
		func(log *slog.Logger) *slog.Logger {
			return log.With("module", moduleName)
		},
	),
)

type Application struct {
	log              *slog.Logger
	subscriptionRepo SubscriptionRepository
}

func New(
	log *slog.Logger,
	subscriptionRepo SubscriptionRepository,
) *Application {
	return &Application{
		log:              log,
		subscriptionRepo: subscriptionRepo,
	}
}

type SubscriptionRepository interface {
	Create(ctx context.Context, subscription entities.Subscription) (entities.Subscription, error)
	GetByID(ctx context.Context, id uuid.UUID) (entities.Subscription, error)
	Update(ctx context.Context, subscription entities.Subscription) (entities.Subscription, error)
	Delete(ctx context.Context, id uuid.UUID) error
	List(ctx context.Context, req subscriptions.ListRequest) ([]entities.Subscription, int64, error)
	CalculateTotalCost(ctx context.Context, req subscriptions.TotalCostRequest) (int, error)
}
