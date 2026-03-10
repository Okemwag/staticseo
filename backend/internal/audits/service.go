package audits

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/rankpulse/backend/internal/infra/database"
)

type Service struct {
	repo *Repository
}

var (
	ErrRunNotFound  = errors.New("run not found")
	ErrSiteNotFound = errors.New("site not found")
)

func NewService(db *database.DB) *Service {
	return &Service{
		repo: NewRepository(db),
	}
}

// CreateRun creates a new audit run
func (s *Service) CreateRun(ctx context.Context, siteID, orgID uuid.UUID, runType, plan string) (*AuditRun, error) {
	siteExists, err := s.repo.SiteBelongsToOrg(ctx, siteID, orgID)
	if err != nil {
		return nil, fmt.Errorf("failed to verify site: %w", err)
	}
	if !siteExists {
		return nil, ErrSiteNotFound
	}

	now := time.Now()
	run := &AuditRun{
		ID:           uuid.New(),
		SiteID:       siteID,
		OrgID:        orgID,
		Status:       "pending",
		RunType:      runType,
		PlanSnapshot: plan,
		CreatedAt:    now,
		UpdatedAt:    now,
	}

	if err := s.repo.CreateRun(ctx, run); err != nil {
		return nil, fmt.Errorf("failed to create run: %w", err)
	}

	return run, nil
}

// GetRun retrieves an audit run by ID
func (s *Service) GetRun(ctx context.Context, runID, orgID uuid.UUID) (*AuditRun, error) {
	run, err := s.repo.GetRun(ctx, runID, orgID)
	if err != nil {
		return nil, fmt.Errorf("failed to get run: %w", err)
	}
	if run == nil {
		return nil, ErrRunNotFound
	}
	return run, nil
}

// ListRunsBySite retrieves recent audit runs for a site
func (s *Service) ListRunsBySite(ctx context.Context, siteID, orgID uuid.UUID, limit int) ([]*AuditRun, error) {
	if limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}

	return s.repo.ListRunsBySite(ctx, siteID, orgID, limit)
}

// GetRunEvents retrieves all events for a run
func (s *Service) GetRunEvents(ctx context.Context, runID, orgID uuid.UUID) ([]*AuditRunEvent, error) {
	// Verify run belongs to org
	_, err := s.repo.GetRun(ctx, runID, orgID)
	if err != nil {
		return nil, err
	}

	return s.repo.ListEvents(ctx, runID)
}

// GetRunFindings retrieves all findings for a run
func (s *Service) GetRunFindings(ctx context.Context, runID, orgID uuid.UUID) ([]*Finding, error) {
	// Verify run belongs to org
	_, err := s.repo.GetRun(ctx, runID, orgID)
	if err != nil {
		return nil, err
	}

	return s.repo.ListFindings(ctx, runID, orgID)
}

// GetRunRecommendations retrieves all recommendations for a run
func (s *Service) GetRunRecommendations(ctx context.Context, runID uuid.UUID) ([]*Recommendation, error) {
	return s.repo.ListRecommendations(ctx, runID)
}

// GetRecommendations is an alias for GetRunRecommendations with org verification
func (s *Service) GetRecommendations(ctx context.Context, runID, orgID uuid.UUID) ([]*Recommendation, error) {
	// Verify run belongs to org
	_, err := s.repo.GetRun(ctx, runID, orgID)
	if err != nil {
		return nil, err
	}

	return s.repo.ListRecommendations(ctx, runID)
}

// Internal methods used by worker

func (s *Service) MarkRunStarted(ctx context.Context, runID uuid.UUID) error {
	return s.repo.MarkRunStarted(ctx, runID)
}

func (s *Service) UpdateRunProgress(ctx context.Context, runID uuid.UUID, discovered, crawled, rendered int) error {
	return s.repo.UpdateRunProgress(ctx, runID, discovered, crawled, rendered)
}

func (s *Service) UpdateRunStatus(ctx context.Context, runID uuid.UUID, status string, errorSummary string) error {
	var errSummaryPtr *string
	if errorSummary != "" {
		errSummaryPtr = &errorSummary
	}
	return s.repo.UpdateRunStatus(ctx, runID, status, errSummaryPtr)
}

func (s *Service) MarkRunCompleted(ctx context.Context, runID uuid.UUID) error {
	// Count findings by severity
	criticalCount, err := s.repo.CountFindingsBySeverity(ctx, runID, "critical")
	if err != nil {
		return err
	}

	findingsCount, err := s.repo.CountFindings(ctx, runID)
	if err != nil {
		return err
	}

	return s.repo.MarkRunCompleted(ctx, runID, findingsCount, criticalCount)
}

func (s *Service) CreateEvent(ctx context.Context, runID uuid.UUID, stage, message string, metadata map[string]interface{}) error {
	event := &AuditRunEvent{
		ID:        uuid.New(),
		RunID:     runID,
		Stage:     stage,
		Message:   message,
		Metadata:  metadata,
		CreatedAt: time.Now(),
	}
	return s.repo.CreateEvent(ctx, event)
}

func (s *Service) CreateFinding(ctx context.Context, finding *Finding) error {
	finding.ID = uuid.New()
	finding.CreatedAt = time.Now()
	return s.repo.CreateFinding(ctx, finding)
}

func (s *Service) CreateRecommendation(ctx context.Context, rec *Recommendation) error {
	rec.ID = uuid.New()
	rec.CreatedAt = time.Now()
	return s.repo.CreateRecommendation(ctx, rec)
}
