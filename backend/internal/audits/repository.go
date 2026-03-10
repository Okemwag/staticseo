package audits

import (
	"context"
	"database/sql"
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"github.com/lib/pq"
	"github.com/rankpulse/backend/internal/infra/database"
)

type Repository struct {
	db *database.DB
}

func NewRepository(db *database.DB) *Repository {
	return &Repository{db: db}
}

// AuditRun operations

func (r *Repository) CreateRun(ctx context.Context, run *AuditRun) error {
	return r.db.QueryRowContext(ctx,
		`INSERT INTO audit_runs (id, site_id, org_id, status, run_type, plan_snapshot, created_at, updated_at)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8) RETURNING id`,
		run.ID, run.SiteID, run.OrgID, run.Status, run.RunType, run.PlanSnapshot, run.CreatedAt, run.UpdatedAt,
	).Scan(&run.ID)
}

func (r *Repository) GetRun(ctx context.Context, runID, orgID uuid.UUID) (*AuditRun, error) {
	run := &AuditRun{}
	err := r.db.QueryRowContext(ctx,
		`SELECT id, site_id, org_id, status, run_type, plan_snapshot, started_at, finished_at, 
		        error_summary, urls_discovered, urls_crawled, urls_rendered, findings_count, 
		        critical_count, created_at, updated_at
		 FROM audit_runs WHERE id = $1 AND org_id = $2`,
		runID, orgID,
	).Scan(&run.ID, &run.SiteID, &run.OrgID, &run.Status, &run.RunType, &run.PlanSnapshot,
		&run.StartedAt, &run.FinishedAt, &run.ErrorSummary, &run.URLsDiscovered, &run.URLsCrawled,
		&run.URLsRendered, &run.FindingsCount, &run.CriticalCount, &run.CreatedAt, &run.UpdatedAt)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return run, nil
}

func (r *Repository) ListRunsBySite(ctx context.Context, siteID, orgID uuid.UUID, limit int) ([]*AuditRun, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT id, site_id, org_id, status, run_type, plan_snapshot, started_at, finished_at, 
		        error_summary, urls_discovered, urls_crawled, urls_rendered, findings_count, 
		        critical_count, created_at, updated_at
		 FROM audit_runs WHERE site_id = $1 AND org_id = $2
		 ORDER BY created_at DESC LIMIT $3`,
		siteID, orgID, limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var runs []*AuditRun
	for rows.Next() {
		run := &AuditRun{}
		if err := rows.Scan(&run.ID, &run.SiteID, &run.OrgID, &run.Status, &run.RunType, &run.PlanSnapshot,
			&run.StartedAt, &run.FinishedAt, &run.ErrorSummary, &run.URLsDiscovered, &run.URLsCrawled,
			&run.URLsRendered, &run.FindingsCount, &run.CriticalCount, &run.CreatedAt, &run.UpdatedAt); err != nil {
			return nil, err
		}
		runs = append(runs, run)
	}
	return runs, rows.Err()
}

func (r *Repository) UpdateRunStatus(ctx context.Context, runID uuid.UUID, status string, errorSummary *string) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE audit_runs SET status = $1, error_summary = $2, updated_at = $3
		 WHERE id = $4`,
		status, errorSummary, time.Now(), runID,
	)
	return err
}

func (r *Repository) UpdateRunProgress(ctx context.Context, runID uuid.UUID, discovered, crawled, rendered int) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE audit_runs SET urls_discovered = $1, urls_crawled = $2, urls_rendered = $3, updated_at = $4
		 WHERE id = $5`,
		discovered, crawled, rendered, time.Now(), runID,
	)
	return err
}

func (r *Repository) MarkRunStarted(ctx context.Context, runID uuid.UUID) error {
	now := time.Now()
	_, err := r.db.ExecContext(ctx,
		`UPDATE audit_runs SET status = 'running', started_at = $1, updated_at = $2
		 WHERE id = $3`,
		now, now, runID,
	)
	return err
}

func (r *Repository) MarkRunCompleted(ctx context.Context, runID uuid.UUID, findingsCount, criticalCount int) error {
	now := time.Now()
	_, err := r.db.ExecContext(ctx,
		`UPDATE audit_runs SET status = 'completed', finished_at = $1, findings_count = $2, 
		        critical_count = $3, updated_at = $4
		 WHERE id = $5`,
		now, findingsCount, criticalCount, now, runID,
	)
	return err
}

// Event operations

func (r *Repository) CreateEvent(ctx context.Context, event *AuditRunEvent) error {
	metadataJSON, err := json.Marshal(event.Metadata)
	if err != nil {
		return err
	}

	return r.db.QueryRowContext(ctx,
		`INSERT INTO audit_run_events (id, run_id, stage, message, metadata, created_at)
		 VALUES ($1, $2, $3, $4, $5, $6) RETURNING id`,
		event.ID, event.RunID, event.Stage, event.Message, metadataJSON, event.CreatedAt,
	).Scan(&event.ID)
}

func (r *Repository) ListEvents(ctx context.Context, runID uuid.UUID) ([]*AuditRunEvent, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT id, run_id, stage, message, metadata, created_at
		 FROM audit_run_events WHERE run_id = $1 ORDER BY created_at ASC`,
		runID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var events []*AuditRunEvent
	for rows.Next() {
		event := &AuditRunEvent{}
		var metadataJSON []byte
		if err := rows.Scan(&event.ID, &event.RunID, &event.Stage, &event.Message, &metadataJSON, &event.CreatedAt); err != nil {
			return nil, err
		}
		if len(metadataJSON) > 0 {
			json.Unmarshal(metadataJSON, &event.Metadata)
		}
		events = append(events, event)
	}
	return events, rows.Err()
}

// Finding operations

func (r *Repository) CreateFinding(ctx context.Context, finding *Finding) error {
	evidenceJSON, err := json.Marshal(finding.Evidence)
	if err != nil {
		return err
	}

	return r.db.QueryRowContext(ctx,
		`INSERT INTO findings (id, run_id, site_id, org_id, category, code, severity, title, 
		                       description, evidence, affected_count, sample_urls, impact_score, 
		                       effort_score, priority_score, created_at)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16) RETURNING id`,
		finding.ID, finding.RunID, finding.SiteID, finding.OrgID, finding.Category, finding.Code,
		finding.Severity, finding.Title, finding.Description, evidenceJSON, finding.AffectedCount,
		pq.Array(finding.SampleURLs), finding.ImpactScore, finding.EffortScore, finding.PriorityScore,
		finding.CreatedAt,
	).Scan(&finding.ID)
}

func (r *Repository) ListFindings(ctx context.Context, runID, orgID uuid.UUID) ([]*Finding, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT id, run_id, site_id, org_id, category, code, severity, title, description, 
		        evidence, affected_count, sample_urls, impact_score, effort_score, priority_score, created_at
		 FROM findings WHERE run_id = $1 AND org_id = $2 ORDER BY priority_score DESC`,
		runID, orgID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var findings []*Finding
	for rows.Next() {
		finding := &Finding{}
		var evidenceJSON []byte
		if err := rows.Scan(&finding.ID, &finding.RunID, &finding.SiteID, &finding.OrgID, &finding.Category,
			&finding.Code, &finding.Severity, &finding.Title, &finding.Description, &evidenceJSON,
			&finding.AffectedCount, pq.Array(&finding.SampleURLs), &finding.ImpactScore, &finding.EffortScore,
			&finding.PriorityScore, &finding.CreatedAt); err != nil {
			return nil, err
		}
		if len(evidenceJSON) > 0 {
			json.Unmarshal(evidenceJSON, &finding.Evidence)
		}
		findings = append(findings, finding)
	}
	return findings, rows.Err()
}

func (r *Repository) CountFindings(ctx context.Context, runID uuid.UUID) (int, error) {
	var count int
	err := r.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM findings WHERE run_id = $1`,
		runID,
	).Scan(&count)
	return count, err
}

func (r *Repository) CountFindingsBySeverity(ctx context.Context, runID uuid.UUID, severity string) (int, error) {
	var count int
	err := r.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM findings WHERE run_id = $1 AND severity = $2`,
		runID, severity,
	).Scan(&count)
	return count, err
}

// Recommendation operations

func (r *Repository) CreateRecommendation(ctx context.Context, rec *Recommendation) error {
	stepsJSON, err := json.Marshal(rec.Steps)
	if err != nil {
		return err
	}

	return r.db.QueryRowContext(ctx,
		`INSERT INTO recommendations (id, run_id, title, rationale, steps, related_finding_ids, 
		                              priority_score, created_at)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8) RETURNING id`,
		rec.ID, rec.RunID, rec.Title, rec.Rationale, stepsJSON,
		pq.Array(rec.RelatedFindingIDs), rec.PriorityScore, rec.CreatedAt,
	).Scan(&rec.ID)
}

func (r *Repository) ListRecommendations(ctx context.Context, runID uuid.UUID) ([]*Recommendation, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT id, run_id, title, rationale, steps, related_finding_ids, priority_score, created_at
		 FROM recommendations WHERE run_id = $1 ORDER BY priority_score DESC`,
		runID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var recommendations []*Recommendation
	for rows.Next() {
		rec := &Recommendation{}
		var stepsJSON []byte
		if err := rows.Scan(&rec.ID, &rec.RunID, &rec.Title, &rec.Rationale, &stepsJSON,
			pq.Array(&rec.RelatedFindingIDs), &rec.PriorityScore, &rec.CreatedAt); err != nil {
			return nil, err
		}
		if len(stepsJSON) > 0 {
			json.Unmarshal(stepsJSON, &rec.Steps)
		}
		recommendations = append(recommendations, rec)
	}
	return recommendations, rows.Err()
}

func (r *Repository) SiteBelongsToOrg(ctx context.Context, siteID, orgID uuid.UUID) (bool, error) {
	var exists bool
	err := r.db.QueryRowContext(ctx,
		`SELECT EXISTS (SELECT 1 FROM sites WHERE id = $1 AND org_id = $2 AND status != 'deleted')`,
		siteID, orgID,
	).Scan(&exists)
	return exists, err
}
