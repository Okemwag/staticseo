package jobs

import (
	"time"

	"github.com/hibiken/asynq"
	"github.com/rankpulse/backend/internal/infra/config"
	"go.uber.org/zap"
)

type Scheduler struct {
	scheduler *asynq.Scheduler
	logger    *zap.Logger
}

func NewScheduler(cfg *config.Config, logger *zap.Logger) (*Scheduler, error) {
	redisOpt, err := asynq.ParseRedisURI(cfg.Redis.URL)
	if err != nil {
		return nil, err
	}

	location, err := time.LoadLocation("UTC")
	if err != nil {
		return nil, err
	}

	scheduler := asynq.NewScheduler(redisOpt, &asynq.SchedulerOpts{
		Location: location,
		LogLevel: asynq.InfoLevel,
	})

	return &Scheduler{
		scheduler: scheduler,
		logger:    logger,
	}, nil
}

func (s *Scheduler) Start() error {
	// TODO: Register scheduled tasks here
	// Example: Daily cleanup, recurring audits, etc.

	// For now, scheduled audits are triggered by checking sites with schedule_frequency
	// and next_run_at fields in the database

	return s.scheduler.Run()
}

func (s *Scheduler) Stop() {
	s.scheduler.Shutdown()
}

// RegisterRecurringAudit registers a recurring audit task
func (s *Scheduler) RegisterRecurringAudit(entryID, cronspec, siteID string) error {
	// This will be implemented when we add the scheduler
	// For MVP, we'll use a simpler approach with periodic polling
	return nil
}
