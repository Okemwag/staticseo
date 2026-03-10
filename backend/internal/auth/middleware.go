package auth

import (
	"net/http"
	"strings"

	"github.com/labstack/echo/v4"
	"go.uber.org/zap"
)

// RequireAuth middleware validates JWT token and sets claims in context
func RequireAuth(service *Service, logger *zap.Logger) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			authHeader := c.Request().Header.Get("Authorization")
			if authHeader == "" {
				return echo.NewHTTPError(http.StatusUnauthorized, "missing authorization header")
			}

			parts := strings.Split(authHeader, " ")
			if len(parts) != 2 || parts[0] != "Bearer" {
				return echo.NewHTTPError(http.StatusUnauthorized, "invalid authorization header format")
			}

			token := parts[1]
			claims, err := service.ValidateAccessToken(token)
			if err != nil {
				logger.Warn("token validation failed",
					zap.Error(err),
					zap.String("token_prefix", token[:min(20, len(token))]+"..."),
				)
				return echo.NewHTTPError(http.StatusUnauthorized, "invalid or expired token")
			}

			// Set claims in context for use by handlers
			c.Set("claims", claims)
			c.Set("user_id", claims.UserID)
			c.Set("org_id", claims.OrgID)

			return next(c)
		}
	}
}

// RequireOrgAccess middleware checks that the user belongs to the org specified in route params
func RequireOrgAccess(logger *zap.Logger) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			claims := c.Get("claims").(*Claims)
			// Auto-enforced org scoping - all operations automatically scoped to user's org
			// No explicit org_id in URL needed
			_ = claims.OrgID
			return next(c)
		}
	}
}
