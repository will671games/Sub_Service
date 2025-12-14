package transport

import (
	"context"
	"fmt"
	"log/slog"
	"subscription-service/internal/config"
	"subscription-service/internal/transport/handlers/subscriptions"
	"subscription-service/pkg/validator"

	playground "github.com/go-playground/validator/v10"
	"github.com/labstack/echo/v4"
	"go.uber.org/fx"
)

const moduleName = "transport"

var Module = fx.Module(
	moduleName,
	subscriptions.Module,
	fx.Provide(
		NewHandlers,
		NewEchoServer,
	),
	fx.Decorate(
		func(log *slog.Logger) *slog.Logger {
			return log.With("module", moduleName)
		},
	),
)

func NewEchoServer(lc fx.Lifecycle, handlers *Handlers, valid *playground.Validate, cfg config.HttpConfig, log *slog.Logger) *echo.Echo {
	echoRouter := echo.New()

	echoRouter.HideBanner = true

	echoRouter.Validator = &validator.CustomEchoValidator{
		Validator: valid,
	}

	echoRouter.HTTPErrorHandler = CustomErrorHandler

	handlers.Registry(echoRouter)

	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			go func() {
				err := echoRouter.Start(fmt.Sprintf(":%s", cfg.Port))
				if err != nil {
					log.ErrorContext(ctx, "starting http echo server", slog.String("error", err.Error()))
					return
				}
			}()
			return nil
		},
		OnStop: func(ctx context.Context) error {
			return echoRouter.Shutdown(ctx)
		},
	})

	return echoRouter
}




