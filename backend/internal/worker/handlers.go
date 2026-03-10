package worker

import (
	"context"
	"encoding/json"

	"github.com/google/uuid"
	"github.com/hibiken/asynq"
	"github.com/rankpulse/backend/internal/jobs"
	"go.uber.org/zap"
)

// Handlers contains task handlers
type Handlers struct {
	pipeline *PipelineOrchestrator
	logger   *zap.Logger
}

// NewHandlers creates new task handlers
func NewHandlers(pipeline *PipelineOrchestrator, logger *zap.Logger) *Handlers {
	return &Handlers{
		pipeline: pipeline,
		logger:   logger,
	}
}

// HandleAuditRun handles audit run tasks
func (h *Handlers) HandleAuditRun(ctx context.Context, task *asynq.Task) error {
	var payload jobs.AuditRunPayload
	if err := json.Unmarshal(task.Payload(), &payload); err != nil {
		return err
	}

	h.logger.Info("processing audit run",
		zap.String("run_id", payload.RunID),
		zap.String("site_id", payload.SiteID))

	runID, _ := uuid.Parse(payload.RunID)
	siteID, _ := uuid.Parse(payload.SiteID)
	orgID, _ := uuid.Parse(payload.OrgID)

	return h.pipeline.RunAuditPipeline(ctx, runID, siteID, orgID)
}
