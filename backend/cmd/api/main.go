package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"github.com/rankpulse/backend/internal/audits"
	"github.com/rankpulse/backend/internal/auth"
	"github.com/rankpulse/backend/internal/billing"
	"github.com/rankpulse/backend/internal/email"
	"github.com/rankpulse/backend/internal/infra/config"
	"github.com/rankpulse/backend/internal/infra/database"
	"github.com/rankpulse/backend/internal/infra/logger"
	"github.com/rankpulse/backend/internal/infra/redis"
	"github.com/rankpulse/backend/internal/jobs"
	"github.com/rankpulse/backend/internal/sites"
	"go.uber.org/zap"
)

func main() {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to load config: %v\n", err)
		os.Exit(1)
	}

	// Initialize logger
	log, err := logger.New(cfg.App.LogLevel)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to initialize logger: %v\n", err)
		os.Exit(1)
	}
	defer log.Sync()

	log.Info("Starting RankPulse API server",
		zap.String("env", cfg.App.Env),
		zap.String("version", "1.0.0"),
	)

	// Initialize database
	db, err := database.New(cfg.Database.URL)
	if err != nil {
		log.Fatal("Failed to connect to database", zap.Error(err))
	}
	defer db.Close()

	log.Info("Database connection established")

	// Initialize Redis
	redisClient, err := redis.New(cfg.Redis.URL)
	if err != nil {
		log.Fatal("Failed to connect to Redis", zap.Error(err))
	}
	defer redisClient.Close()

	log.Info("Redis connection established")

	// Initialize services
	emailService := email.NewService(cfg.Email.Provider)

	authRepo := auth.NewRepository(db)
	authService := auth.NewService(
		authRepo,
		cfg.Auth.JWTSecret,
		cfg.Auth.AccessTokenDuration,
		cfg.Auth.RefreshTokenDuration,
	)
	authHandler := auth.NewHandler(authService, emailService, cfg.App.BaseURL, log)

	billingRepo := billing.NewRepository(db)
	billingService := billing.NewService(billingRepo, cfg, log)
	billingHandler := billing.NewHandler(billingService, log)
	billingWebhook := billing.NewWebhookHandler(billingService, cfg.Stripe.WebhookSecret, log)

	sitesService := sites.NewService(db)
	sitesHandler := sites.NewHandler(sitesService, billingService, log)

	// Initialize job queue (moved up for audits handler)
	jobQueue, err := jobs.NewQueue(cfg)
	if err != nil {
		log.Fatal("Failed to create job queue", zap.Error(err))
	}
	defer jobQueue.Close()

	auditsService := audits.NewService(db)
	auditsHandler := audits.NewHandler(auditsService, sitesService, billingService, jobQueue, log)

	// Initialize Echo
	e := echo.New()
	e.HideBanner = true
	e.HidePort = true

	// Middleware
	e.Use(middleware.RequestID())
	e.Use(middleware.Recover())
	e.Use(middleware.CORSWithConfig(middleware.CORSConfig{
		AllowOrigins:     []string{cfg.App.BaseURL, "http://localhost:3000"},
		AllowMethods:     []string{http.MethodGet, http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete, http.MethodOptions},
		AllowHeaders:     []string{echo.HeaderOrigin, echo.HeaderContentType, echo.HeaderAccept, echo.HeaderAuthorization},
		AllowCredentials: true,
	}))
	e.Use(LoggerMiddleware(log))

	// Health check
	e.GET("/v1/healthz", func(c echo.Context) error {
		if err := db.Health(); err != nil {
			return c.JSON(http.StatusServiceUnavailable, map[string]string{
				"status": "unhealthy",
				"error":  err.Error(),
			})
		}
		return c.JSON(http.StatusOK, map[string]string{
			"status": "healthy",
		})
	})

	e.GET("/v1/version", func(c echo.Context) error {
		return c.JSON(http.StatusOK, map[string]string{
			"version": "1.0.0",
			"env":     cfg.App.Env,
		})
	})

	// Register route handlers
	auth.RegisterRoutes(e, authHandler, authService, log)
	sites.RegisterRoutes(e, sitesHandler, authService, log)
	audits.RegisterRoutes(e, auditsHandler, authService, log)
	billing.RegisterRoutes(e, billingHandler, billingWebhook, authService, log)

	// Start server
	go func() {
		addr := ":8080"
		log.Info("Server starting", zap.String("addr", addr))
		if err := e.Start(addr); err != nil && err != http.ErrServerClosed {
			log.Fatal("Server failed to start", zap.Error(err))
		}
	}()

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	<-quit

	log.Info("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := e.Shutdown(ctx); err != nil {
		log.Fatal("Server forced to shutdown", zap.Error(err))
	}

	log.Info("Server exited")
}

func LoggerMiddleware(log *zap.Logger) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			start := time.Now()

			err := next(c)

			req := c.Request()
			res := c.Response()

			log.Info("HTTP request",
				zap.String("request_id", c.Response().Header().Get(echo.HeaderXRequestID)),
				zap.String("method", req.Method),
				zap.String("path", req.URL.Path),
				zap.Int("status", res.Status),
				zap.Duration("latency", time.Since(start)),
				zap.String("remote_ip", c.RealIP()),
			)

			return err
		}
	}
}
