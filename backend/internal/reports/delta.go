package reports

import (
	"context"
	"database/sql"
	"time"

	"github.com/google/uuid"
	"github.com/rankpulse/backend/internal/infra/database"
)

// DeltaComparer compares audit runs to find improvements/regressions
type DeltaComparer struct {
	db *database.DB
}

// NewDeltaComparer creates a new delta comparer
func NewDeltaComparer(db *database.DB) *DeltaComparer {
	return &DeltaComparer{db: db}
}

// Delta represents changes between runs
type Delta struct {
	NewCriticalFindings      int
	ResolvedCriticalFindings int
	NewFindings              int
	ResolvedFindings         int
	PerformanceChange        int
}

// CompareToPrevious compares current run with previous run
func (d *DeltaComparer) CompareToPrevious(ctx context.Context, currentRunID, siteID uuid.UUID) (*Delta, error) {
	// Get previous completed run for this site
	var prevRunID uuid.UUID
	err := d.db.QueryRowContext(ctx,
		`SELECT id FROM audit_runs 
		 WHERE site_id = $1 AND status = 'completed' AND id != $2
		 ORDER BY created_at DESC LIMIT 1`,
		siteID, currentRunID,
	).Scan(&prevRunID)

	if err == sql.ErrNoRows {
		// No previous run
		return &Delta{}, nil
	}
	if err != nil {
		return nil, err
	}

	delta := &Delta{}

	// Compare critical findings count
	var currCritical, prevCritical int
	d.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM findings WHERE run_id = $1 AND severity = 'critical'`,
		currentRunID).Scan(&currCritical)
	d.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM findings WHERE run_id = $1 AND severity = 'critical'`,
		prevRunID).Scan(&prevCritical)

	delta.NewCriticalFindings = max(0, currCritical-prevCritical)
	delta.ResolvedCriticalFindings = max(0, prevCritical-currCritical)

	// Save delta
	_, err = d.db.ExecContext(ctx,
		`INSERT INTO run_deltas (run_id, prev_run_id, summary_json, created_at)
		 VALUES ($1, $2, $3, $4)`,
		currentRunID, prevRunID, `{}`, time.Now(),
	)

	return delta, err
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
