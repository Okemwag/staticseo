package billing

import (
	"github.com/labstack/echo/v4"
	"github.com/rankpulse/backend/internal/auth"
	"go.uber.org/zap"
)

func RegisterRoutes(e *echo.Echo, handler *Handler, webhookHandler *WebhookHandler, authService *auth.Service, logger *zap.Logger) {
	// Public webhook endpoint (no auth)
	e.POST("/v1/webhooks/stripe", webhookHandler.HandleStripeWebhook)

	// Authenticated billing endpoints
	billing := e.Group("/v1/billing")
	billing.Use(auth.RequireAuth(authService, logger))

	billing.GET("/plans", handler.GetPlans)
	billing.POST("/checkout", handler.CreateCheckout)
	billing.GET("/subscription", handler.GetSubscription)
	billing.POST("/portal", handler.CreatePortalSession)
}
