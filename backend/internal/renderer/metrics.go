package renderer

import (
	"context"

	"github.com/google/uuid"
	"github.com/rankpulse/backend/internal/infra/database"
)

// MetricsRepository handles page metrics storage
type MetricsRepository struct {
	db *database.DB
}

// NewMetricsRepository creates a new metrics repository
func NewMetricsRepository(db *database.DB) *MetricsRepository {
	return &MetricsRepository{db: db}
}

// SaveMetrics stores Lighthouse metrics to database
func (r *MetricsRepository) SaveMetrics(ctx context.Context, runID uuid.UUID, urlHash string, metrics *LighthouseResult) error {
	_, err := r.db.ExecContext(ctx,
		`INSERT INTO page_metrics (id, run_id, url, url_hash, lcp_ms, cls, inp_ms, ttfb_ms, 
		                           fcp_ms, speed_index, lighthouse_score, lighthouse_json_key, lab_timestamp)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, NOW())`,
		uuid.New(), runID, metrics.URL, urlHash, metrics.LCP, metrics.CLS, 0, // INP not in Lighthouse
		0, metrics.FCP, metrics.SpeedIndex, metrics.PerformanceScore, "",
	)
	return err
}

// GetMetrics retrieves metrics for a run
func (r *MetricsRepository) GetMetrics(ctx context.Context, runID uuid.UUID) ([]MetricResult, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT url, lcp_ms, cls, fcp_ms, speed_index, lighthouse_score
		 FROM page_metrics WHERE run_id = $1`,
		runID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []MetricResult
	for rows.Next() {
		var m MetricResult
		if err := rows.Scan(&m.URL, &m.LCP, &m.CLS, &m.FCP, &m.SpeedIndex, &m.LighthouseScore); err != nil {
			return nil, err
		}
		results = append(results, m)
	}
	return results, rows.Err()
}

// MetricResult represents metrics query result
type MetricResult struct {
	URL             string
	LCP             int
	CLS             float64
	FCP             int
	SpeedIndex      int
	LighthouseScore int
}
