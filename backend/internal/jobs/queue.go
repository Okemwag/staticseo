package jobs

import (
	"context"
	"fmt"

	"github.com/hibiken/asynq"
	"github.com/rankpulse/backend/internal/infra/config"
)

type Queue struct {
	client *asynq.Client
}

func NewQueue(cfg *config.Config) (*Queue, error) {
	redisOpt, err := asynq.ParseRedisURI(cfg.Redis.URL)
	if err != nil {
		return nil, fmt.Errorf("failed to parse redis URL: %w", err)
	}

	client := asynq.NewClient(redisOpt)

	return &Queue{
		client: client,
	}, nil
}

func (q *Queue) Close() error {
	return q.client.Close()
}

// EnqueueAuditRun enqueues a new audit run job
func (q *Queue) EnqueueAuditRun(ctx context.Context, runID, siteID, orgID string) error {
	task, err := NewAuditRunTask(runID, siteID, orgID)
	if err != nil {
		return err
	}

	info, err := q.client.EnqueueContext(ctx, task)
	if err != nil {
		return fmt.Errorf("failed to enqueue task: %w", err)
	}

	_ = info // Task info available for logging
	return nil
}
