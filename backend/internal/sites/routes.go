package sites

import (
	"github.com/labstack/echo/v4"
	"github.com/rankpulse/backend/internal/auth"
	"go.uber.org/zap"
)

func RegisterRoutes(e *echo.Echo, handler *Handler, authService *auth.Service, logger *zap.Logger) {
	sites := e.Group("/v1/sites")
	sites.Use(auth.RequireAuth(authService, logger))

	sites.POST("", handler.Create)
	sites.GET("", handler.List)
	sites.GET("/:id", handler.Get)
	sites.PATCH("/:id", handler.Update)
	sites.DELETE("/:id", handler.Delete)
	sites.GET("/:id/settings", handler.GetSettings)
	sites.PATCH("/:id/settings", handler.UpdateSettings)
}
