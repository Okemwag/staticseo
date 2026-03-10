package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/hibiken/asynq"
	"github.com/rankpulse/backend/internal/audits"
	"github.com/rankpulse/backend/internal/infra/config"
	"github.com/rankpulse/backend/internal/infra/database"
	"github.com/rankpulse/backend/internal/infra/logger"
	"github.com/rankpulse/backend/internal/jobs"
	"github.com/rankpulse/backend/internal/sites"
	"github.com/rankpulse/backend/internal/worker"
	"go.uber.org/zap"
)

func main() {
	// Load config
	cfg, err := config.Load()
	if err != nil {
		log.Fatal("Failed to load config:", err)
	}

	// Initialize logger
	appLogger, err := logger.New(cfg.App.LogLevel)
	if err != nil {
		log.Fatal("Failed to initialize logger:", err)
	}
	defer appLogger.Sync()

	appLogger.Info("Starting worker", zap.String("env", cfg.App.Env))

	// Initialize database
	db, err := database.New(cfg.Database.URL)
	if err != nil {
		appLogger.Fatal("Failed to connect to database", zap.Error(err))
	}
	defer db.Close()

	// Initialize services
	auditsService := audits.NewService(db)
	sitesService := sites.NewService(db)

	// Initialize pipeline orchestrator
	pipeline := worker.NewPipelineOrchestrator(db, auditsService, sitesService, appLogger)

	// Initialize handlers
	handlers := worker.NewHandlers(pipeline, appLogger)

	// Create asynq server
	redisOpt, err := asynq.ParseRedisURI(cfg.Redis.URL)
	if err != nil {
		appLogger.Fatal("Failed to parse Redis URL", zap.Error(err))
	}

	srv := asynq.NewServer(redisOpt, asynq.Config{
		Concurrency: 10,
		Queues: map[string]int{
			"critical": 6,
			"default":  3,
			"low":      1,
		},
	})

	// Register task handlers
	mux := asynq.NewServeMux()
	mux.HandleFunc(jobs.TypeAuditRun, handlers.HandleAuditRun)

	// Start server
	appLogger.Info("Worker server starting...")

	// Graceful shutdown
	done := make(chan os.Signal, 1)
	signal.Notify(done, os.Interrupt, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		if err := srv.Run(mux); err != nil {
			appLogger.Fatal("Worker server failed", zap.Error(err))
		}
	}()

	<-done
	appLogger.Info("Shutting down worker...")
	srv.Shutdown()
}
