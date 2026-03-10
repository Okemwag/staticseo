package audits

import (
	"github.com/labstack/echo/v4"
	"github.com/rankpulse/backend/internal/auth"
	"go.uber.org/zap"
)

func RegisterRoutes(e *echo.Echo, handler *Handler, authService *auth.Service, logger *zap.Logger) {
	// Routes for site-specific runs
	sites := e.Group("/v1/sites/:siteId/runs")
	sites.Use(auth.RequireAuth(authService, logger))
	sites.POST("", handler.CreateRun)
	sites.GET("", handler.ListRunsBySite)
	
	// Routes for specific run under a site
	siteRun := e.Group("/v1/sites/:siteId/runs/:runId")
	siteRun.Use(auth.RequireAuth(authService, logger))
	siteRun.GET("", handler.GetRun)
	siteRun.GET("/events", handler.GetRunEvents)
	siteRun.GET("/findings", handler.GetRunFindings)
	siteRun.GET("/report", handler.GetRunReport)

	// Alternative routes for run details (backward compatibility)
	runs := e.Group("/v1/runs/:runId")
	runs.Use(auth.RequireAuth(authService, logger))
	runs.GET("", handler.GetRun)
	runs.GET("/events", handler.GetRunEvents)
	runs.GET("/findings", handler.GetRunFindings)
	runs.GET("/report", handler.GetRunReport)
}
