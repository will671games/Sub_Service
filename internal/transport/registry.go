package transport

import (
	"log/slog"

	"subscription-service/internal/transport/handlers/subscriptions"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	slogctx "github.com/veqryn/slog-context"
)

type Handlers struct {
	logger        *slog.Logger
	subscriptions *subscriptions.Handlers
}

func NewHandlers(
	logger *slog.Logger,
	subscriptionsHandlers *subscriptions.Handlers,
) *Handlers {
	return &Handlers{
		logger:        logger,
		subscriptions: subscriptionsHandlers,
	}
}

func (h *Handlers) Registry(e *echo.Echo) {
	e.Use(middleware.Recover())
	e.Use(middleware.RequestIDWithConfig(middleware.RequestIDConfig{
		RequestIDHandler: func(context echo.Context, s string) {
			ctx := context.Request().Context()
			ctx = slogctx.Prepend(ctx, slog.String("request_id", s))
			context.SetRequest(context.Request().WithContext(ctx))
		},
	}))

	e.Use(
		middleware.RequestLoggerWithConfig(
			middleware.RequestLoggerConfig{
				LogError:     true,
				LogURI:       true,
				LogStatus:    true,
				LogMethod:    true,
				LogLatency:   true,
				LogRequestID: true,
				LogValuesFunc: func(c echo.Context, v middleware.RequestLoggerValues) error {
					h.logger.InfoContext(c.Request().Context(), "Got request",
						"method", v.Method,
						"uri", v.URI,
						"status", v.Status,
						"error", v.Error,
						"latency", v.Latency,
						"request_id", v.RequestID,
					)
					return nil
				},
			},
		),
	)

	subscriptionsGroup := e.Group("/subscriptions")
	subscriptionsGroup.POST("", h.subscriptions.CreateSubscription)
	subscriptionsGroup.GET("/:id", h.subscriptions.GetSubscription)
	subscriptionsGroup.PUT("/:id", h.subscriptions.UpdateSubscription)
	subscriptionsGroup.DELETE("/:id", h.subscriptions.DeleteSubscription)
	subscriptionsGroup.GET("", h.subscriptions.ListSubscriptions)
	subscriptionsGroup.GET("/total-cost", h.subscriptions.GetTotalCost)
}
