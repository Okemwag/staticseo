package billing

import (
	"encoding/json"
	"io"
	"net/http"

	"github.com/labstack/echo/v4"
	"github.com/stripe/stripe-go/v76"
	"github.com/stripe/stripe-go/v76/webhook"
	"go.uber.org/zap"
)

type WebhookHandler struct {
	service       *Service
	logger        *zap.Logger
	webhookSecret string
}

func NewWebhookHandler(service *Service, webhookSecret string, logger *zap.Logger) *WebhookHandler {
	return &WebhookHandler{
		service:       service,
		logger:        logger,
		webhookSecret: webhookSecret,
	}
}

// HandleStripeWebhook handles Stripe webhook events
func (h *WebhookHandler) HandleStripeWebhook(c echo.Context) error {
	payload, err := io.ReadAll(c.Request().Body)
	if err != nil {
		h.logger.Error("failed to read webhook body", zap.Error(err))
		return echo.NewHTTPError(http.StatusBadRequest, "invalid payload")
	}

	// Verify webhook signature
	event, err := webhook.ConstructEvent(payload, c.Request().Header.Get("Stripe-Signature"), h.webhookSecret)
	if err != nil {
		h.logger.Warn("webhook signature verification failed", zap.Error(err))
		return echo.NewHTTPError(http.StatusBadRequest, "invalid signature")
	}

	h.logger.Info("received webhook", zap.String("type", string(event.Type)))

	// Handle event
	switch event.Type {
	case "checkout.session.completed":
		var session stripe.CheckoutSession
		if err := json.Unmarshal(event.Data.Raw, &session); err != nil {
			return err
		}
		// Subscription created via checkout - handled by subscription.created event
		h.logger.Info("checkout session completed", zap.String("session_id", session.ID))

	case "customer.subscription.created":
		var sub stripe.Subscription
		if err := json.Unmarshal(event.Data.Raw, &sub); err != nil {
			return err
		}
		if err := h.service.HandleSubscriptionCreated(c.Request().Context(), sub.ID, sub.Customer.ID, sub.Metadata); err != nil {
			h.logger.Error("failed to handle subscription created", zap.Error(err))
		}

	case "customer.subscription.updated":
		var sub stripe.Subscription
		if err := json.Unmarshal(event.Data.Raw, &sub); err != nil {
			return err
		}
		if err := h.service.HandleSubscriptionUpdated(c.Request().Context(), sub.ID); err != nil {
			h.logger.Error("failed to handle subscription updated", zap.Error(err))
		}

	case "customer.subscription.deleted":
		var sub stripe.Subscription
		if err := json.Unmarshal(event.Data.Raw, &sub); err != nil {
			return err
		}
		if err := h.service.HandleSubscriptionUpdated(c.Request().Context(), sub.ID); err != nil {
			h.logger.Error("failed to handle subscription deleted", zap.Error(err))
		}

	default:
		h.logger.Debug("unhandled webhook event", zap.String("type", string(event.Type)))
	}

	return c.NoContent(http.StatusOK)
}
