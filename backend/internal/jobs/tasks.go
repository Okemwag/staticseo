package jobs

import (
	"encoding/json"
	"fmt"

	"github.com/hibiken/asynq"
)

// Task type constants
const (
	TypeAuditRun = "audit:run"
)

// AuditRunPayload contains data for audit run task
type AuditRunPayload struct {
	RunID  string `json:"run_id"`
	SiteID string `json:"site_id"`
	OrgID  string `json:"org_id"`
}

// NewAuditRunTask creates a new audit run task
func NewAuditRunTask(runID, siteID, orgID string) (*asynq.Task, error) {
	payload := AuditRunPayload{
		RunID:  runID,
		SiteID: siteID,
		OrgID:  orgID,
	}

	payloadBytes, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal payload: %w", err)
	}

	return asynq.NewTask(TypeAuditRun, payloadBytes), nil
}
