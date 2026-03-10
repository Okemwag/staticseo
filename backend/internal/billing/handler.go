package billing

import (
	"net/http"

	"github.com/go-playground/validator/v10"
	"github.com/labstack/echo/v4"
	"github.com/rankpulse/backend/internal/auth"
	"go.uber.org/zap"
)

type Handler struct {
	service  *Service
	logger   *zap.Logger
	validate *validator.Validate
}

func NewHandler(service *Service, logger *zap.Logger) *Handler {
	return &Handler{
		service:  service,
		logger:   logger,
		validate: validator.New(),
	}
}

// CreateCheckout creates a Stripe Checkout session
func (h *Handler) CreateCheckout(c echo.Context) error {
	claims := c.Get("claims").(*auth.Claims)

	var req CreateCheckoutRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	if err := h.validate.Struct(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}

	sessionURL, err := h.service.CreateCheckoutSession(c.Request().Context(), claims.OrgID, &req)
	if err != nil {
		h.logger.Error("failed to create checkout session", zap.Error(err))
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to create checkout session")
	}

	return c.JSON(http.StatusOK, CheckoutSessionResponse{
		SessionURL: sessionURL,
	})
}

// GetSubscription retrieves the org's subscription
func (h *Handler) GetSubscription(c echo.Context) error {
	claims := c.Get("claims").(*auth.Claims)

	sub, err := h.service.GetSubscription(c.Request().Context(), claims.OrgID)
	if err != nil {
		h.logger.Error("failed to get subscription", zap.Error(err))
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to get subscription")
	}

	if sub == nil {
		return c.JSON(http.StatusOK, map[string]interface{}{
			"subscription": nil,
		})
	}

	return c.JSON(http.StatusOK, sub)
}

// CreatePortalSession creates a billing portal session
func (h *Handler) CreatePortalSession(c echo.Context) error {
	claims := c.Get("claims").(*auth.Claims)

	returnURL := c.QueryParam("return_url")
	if returnURL == "" {
		returnURL = "/app/billing"
	}

	portalURL, err := h.service.CreatePortalSession(c.Request().Context(), claims.OrgID, returnURL)
	if err != nil {
		h.logger.Error("failed to create portal session", zap.Error(err))
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to create portal session")
	}

	return c.JSON(http.StatusOK, map[string]string{
		"portal_url": portalURL,
	})
}

// GetPlans returns available plans
func (h *Handler) GetPlans(c echo.Context) error {
	return c.JSON(http.StatusOK, map[string]interface{}{
		"plans": Plans,
	})
}
