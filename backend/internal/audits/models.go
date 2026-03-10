package audits

import (
	"time"

	"github.com/google/uuid"
)

// AuditRun represents an audit execution
type AuditRun struct {
	ID             uuid.UUID  `json:"id"`
	SiteID         uuid.UUID  `json:"site_id"`
	OrgID          uuid.UUID  `json:"org_id"`
	Status         string     `json:"status"`        // pending, running, completed, failed, partial_failed
	RunType        string     `json:"run_type"`      // one_time, monthly, weekly
	PlanSnapshot   string     `json:"plan_snapshot"` // starter, growth, pro, one_time
	StartedAt      *time.Time `json:"started_at"`
	FinishedAt     *time.Time `json:"finished_at"`
	ErrorSummary   *string    `json:"error_summary,omitempty"` // Changed to *string for NULL support
	URLsDiscovered int        `json:"urls_discovered"`
	URLsCrawled    int        `json:"urls_crawled"`
	URLsRendered   int        `json:"urls_rendered"`
	FindingsCount  int        `json:"findings_count"`
	CriticalCount  int        `json:"critical_count"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
}

// AuditRunEvent tracks progress during audit execution
type AuditRunEvent struct {
	ID        uuid.UUID              `json:"id"`
	RunID     uuid.UUID              `json:"run_id"`
	Stage     string                 `json:"stage"`
	Message   string                 `json:"message"`
	Metadata  map[string]interface{} `json:"metadata,omitempty"`
	CreatedAt time.Time              `json:"created_at"`
}

// Finding represents an identified issue
type Finding struct {
	ID            uuid.UUID              `json:"id"`
	RunID         uuid.UUID              `json:"run_id"`
	SiteID        uuid.UUID              `json:"site_id"`
	OrgID         uuid.UUID              `json:"org_id"`
	Category      string                 `json:"category"` // crawlability, canonicalization, performance, etc
	Code          string                 `json:"code"`     // unique finding code
	Severity      string                 `json:"severity"` // critical, high, medium, low
	Title         string                 `json:"title"`
	Description   string                 `json:"description"`
	Evidence      map[string]interface{} `json:"evidence"`
	AffectedCount int                    `json:"affected_count"`
	SampleURLs    []string               `json:"sample_urls"`
	ImpactScore   int                    `json:"impact_score"`
	EffortScore   int                    `json:"effort_score"`
	PriorityScore float64                `json:"priority_score"`
	CreatedAt     time.Time              `json:"created_at"`
}

// Recommendation provides actionable fix guidance
type Recommendation struct {
	ID                uuid.UUID   `json:"id"`
	RunID             uuid.UUID   `json:"run_id"`
	Title             string      `json:"title"`
	Rationale         string      `json:"rationale"`
	Steps             []string    `json:"steps"`
	RelatedFindingIDs []uuid.UUID `json:"related_finding_ids"`
	PriorityScore     float64     `json:"priority_score"`
	CreatedAt         time.Time   `json:"created_at"`
}

// Request DTOs

type CreateRunRequest struct {
	RunType string `json:"run_type" validate:"required,oneof=one_time monthly weekly"`
}

type RunListResponse struct {
	Runs  []*AuditRun `json:"runs"`
	Total int         `json:"total"`
}

type FindingsListResponse struct {
	Findings []*Finding `json:"findings"`
	Total    int        `json:"total"`
}

type EventsListResponse struct {
	Events []*AuditRunEvent `json:"events"`
	Total  int              `json:"total"`
}
