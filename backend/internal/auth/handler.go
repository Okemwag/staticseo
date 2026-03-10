package auth

import (
	"net/http"
	"strings"

	"github.com/go-playground/validator/v10"
	"github.com/labstack/echo/v4"
	"github.com/rankpulse/backend/internal/email"
	"go.uber.org/zap"
)

type Handler struct {
	service      *Service
	emailService email.Service
	logger       *zap.Logger
	validate     *validator.Validate
	baseURL      string
}

func NewHandler(service *Service, emailService email.Service, baseURL string, logger *zap.Logger) *Handler {
	return &Handler{
		service:      service,
		emailService: emailService,
		logger:       logger,
		validate:     validator.New(),
		baseURL:      baseURL,
	}
}

func (h *Handler) Signup(c echo.Context) error {
	var req SignupRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	if err := h.validate.Struct(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}

	resp, err := h.service.Signup(c.Request().Context(), &req)
	if err != nil {
		h.logger.Error("signup failed", zap.Error(err), zap.String("email", req.Email))
		if strings.Contains(err.Error(), "already exists") {
			return echo.NewHTTPError(http.StatusConflict, err.Error())
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to create account")
	}

	h.logger.Info("user signed up", zap.String("user_id", resp.User.ID.String()), zap.String("email", resp.User.Email))
	return c.JSON(http.StatusCreated, resp)
}

func (h *Handler) Login(c echo.Context) error {
	var req LoginRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	if err := h.validate.Struct(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}

	resp, err := h.service.Login(c.Request().Context(), &req)
	if err != nil {
		h.logger.Warn("login failed", zap.Error(err), zap.String("email", req.Email))
		return echo.NewHTTPError(http.StatusUnauthorized, "invalid credentials")
	}

	h.logger.Info("user logged in", zap.String("user_id", resp.User.ID.String()), zap.String("email", resp.User.Email))
	return c.JSON(http.StatusOK, resp)
}

func (h *Handler) Refresh(c echo.Context) error {
	var req RefreshRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	if err := h.validate.Struct(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}

	resp, err := h.service.Refresh(c.Request().Context(), req.RefreshToken)
	if err != nil {
		h.logger.Warn("token refresh failed", zap.Error(err))
		return echo.NewHTTPError(http.StatusUnauthorized, "invalid refresh token")
	}

	return c.JSON(http.StatusOK, resp)
}

func (h *Handler) Logout(c echo.Context) error {
	var req RefreshRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	if err := h.service.Logout(c.Request().Context(), req.RefreshToken); err != nil {
		h.logger.Error("logout failed", zap.Error(err))
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to logout")
	}

	return c.NoContent(http.StatusNoContent)
}

func (h *Handler) GetMe(c echo.Context) error {
	claims := c.Get("claims").(*Claims)

	user, err := h.service.GetUserByID(c.Request().Context(), claims.UserID)
	if err != nil {
		h.logger.Error("failed to get user", zap.Error(err), zap.String("user_id", claims.UserID.String()))
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to get user")
	}

	if user == nil {
		return echo.NewHTTPError(http.StatusNotFound, "user not found")
	}

	return c.JSON(http.StatusOK, user)
}

func (h *Handler) RequestPasswordReset(c echo.Context) error {
	var req PasswordResetRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	if err := h.validate.Struct(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}

	// Generate reset token
	token, user, err := h.service.RequestPasswordReset(c.Request().Context(), req.Email)
	if err != nil {
		h.logger.Error("failed to request password reset", zap.Error(err))
		// Still return success to prevent email enumeration
	}

	// Send email if user exists
	if user != nil && token != "" {
		resetURL := h.baseURL + "/reset-password?token=" + token
		if err := h.emailService.SendPasswordReset(user.Email, user.Name, resetURL); err != nil {
			h.logger.Error("failed to send password reset email", zap.Error(err))
		}
		h.logger.Info("password reset requested", zap.String("email", req.Email))
	}

	// Always return success to prevent email enumeration
	return c.JSON(http.StatusOK, map[string]string{
		"message": "If an account with that email exists, a password reset link has been sent.",
	})
}

func (h *Handler) ResetPassword(c echo.Context) error {
	var req PasswordResetConfirm
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	if err := h.validate.Struct(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}

	if err := h.service.ResetPassword(c.Request().Context(), req.Token, req.NewPassword); err != nil {
		h.logger.Warn("password reset failed", zap.Error(err))
		if strings.Contains(err.Error(), "invalid or expired") {
			return echo.NewHTTPError(http.StatusBadRequest, "invalid or expired reset token")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to reset password")
	}

	h.logger.Info("password reset successful")
	return c.JSON(http.StatusOK, map[string]string{
		"message": "Password has been reset successfully. Please log in with your new password.",
	})
}
