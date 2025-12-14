package subscriptions

import (
	"log/slog"

	"go.uber.org/fx"
)

const moduleName = "subscriptions_handler"

var Module = fx.Module(
	moduleName,
	fx.Provide(
		NewHandlers,
	),
	fx.Decorate(
		func(log *slog.Logger) *slog.Logger {
			return log.With("module", moduleName)
		},
	),
)
