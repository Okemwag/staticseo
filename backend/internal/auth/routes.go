package auth

import (
	"github.com/labstack/echo/v4"
)

func RegisterRoutes(e *echo.Echo, handler *Handler) {
	// Public auth routes
	auth := e.Group("/v1/auth")
	auth.POST("/signup", handler.Signup)
	auth.POST("/login", handler.Login)
	auth.POST("/refresh", handler.Refresh)
	auth.POST("/logout", handler.Logout)
	auth.POST("/request-password-reset", handler.RequestPasswordReset)
	auth.POST("/reset-password", handler.ResetPassword)

	// Protected routes
	auth.GET("/me", handler.GetMe)
}
