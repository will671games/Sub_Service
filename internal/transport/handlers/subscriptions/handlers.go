package subscriptions

import (
	"log/slog"
	"subscription-service/internal/application"
	"subscription-service/internal/storage/subscriptions"
)

type Handlers struct {
	log              *slog.Logger
	app              *application.Application
	subscriptionRepo *subscriptions.Repo
}

func NewHandlers(
	log *slog.Logger,
	app *application.Application,
	subscriptionRepo *subscriptions.Repo,
) *Handlers {
	return &Handlers{
		log:              log,
		app:              app,
		subscriptionRepo: subscriptionRepo,
	}
}
