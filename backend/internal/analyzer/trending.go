package analyzer

import (
	"math"
	"time"
)

// TrendingMetrics contains historical metrics for a site
type TrendingMetrics struct {
	SiteID           string
	Runs             []RunSnapshot
	TrendDirection   string // "improving", "declining", "stable"
	HealthTrend      []float64
	FindingsTrend    []int
	PerformanceTrend []float64
}

// RunSnapshot contains key metrics from a single run
type RunSnapshot struct {
	RunID            string
	CreatedAt        time.Time
	HealthScore      float64
	TotalFindings    int
	CriticalFindings int
	HighFindings     int
	MediumFindings   int
	LowFindings      int
	PagesCrawled     int
	AvgLoadTime      float64
	AvgLCP           float64
	AvgCLS           float64
	IndexedPages     int
}

// TrendComparison contains comparison between current and historical data
type TrendComparison struct {
	Current        *RunSnapshot
	Previous       *RunSnapshot
	WeekAgo        *RunSnapshot
	MonthAgo       *RunSnapshot
	HealthDelta    float64
	FindingsDelta  int
	TrendDirection string
	Improvements   []TrendItem
	Regressions    []TrendItem
	Unchanged      []TrendItem
}

// TrendItem represents a single trending metric
type TrendItem struct {
	Metric        string
	CurrentValue  float64
	PreviousValue float64
	Delta         float64
	DeltaPercent  float64
	Direction     string // "up", "down", "stable"
	IsPositive    bool   // Whether the direction is good
}

// TrendAnalyzer performs historical trend analysis
type TrendAnalyzer struct {
	significanceThreshold float64 // Minimum % change to be significant
}

// NewTrendAnalyzer creates a new trend analyzer
func NewTrendAnalyzer() *TrendAnalyzer {
	return &TrendAnalyzer{
		significanceThreshold: 5.0, // 5% change threshold
	}
}

// AnalyzeTrends analyzes trends from multiple run snapshots
func (ta *TrendAnalyzer) AnalyzeTrends(runs []RunSnapshot) *TrendingMetrics {
	if len(runs) == 0 {
		return &TrendingMetrics{TrendDirection: "unknown"}
	}

	metrics := &TrendingMetrics{
		Runs:             runs,
		HealthTrend:      make([]float64, len(runs)),
		FindingsTrend:    make([]int, len(runs)),
		PerformanceTrend: make([]float64, len(runs)),
	}

	// Extract trends
	for i, run := range runs {
		metrics.HealthTrend[i] = run.HealthScore
		metrics.FindingsTrend[i] = run.TotalFindings
		metrics.PerformanceTrend[i] = run.AvgLoadTime
	}

	// Calculate overall trend direction using linear regression
	metrics.TrendDirection = ta.calculateTrendDirection(metrics.HealthTrend)

	return metrics
}

// CompareRuns compares two runs and generates a detailed comparison
func (ta *TrendAnalyzer) CompareRuns(current, previous *RunSnapshot) *TrendComparison {
	if previous == nil {
		return &TrendComparison{
			Current:        current,
			TrendDirection: "new",
		}
	}

	comparison := &TrendComparison{
		Current:       current,
		Previous:      previous,
		HealthDelta:   current.HealthScore - previous.HealthScore,
		FindingsDelta: current.TotalFindings - previous.TotalFindings,
		Improvements:  []TrendItem{},
		Regressions:   []TrendItem{},
		Unchanged:     []TrendItem{},
	}

	// Analyze each metric
	ta.analyzeMetric(comparison, "Health Score", current.HealthScore, previous.HealthScore, true)
	ta.analyzeMetric(comparison, "Total Findings", float64(current.TotalFindings), float64(previous.TotalFindings), false)
	ta.analyzeMetric(comparison, "Critical Findings", float64(current.CriticalFindings), float64(previous.CriticalFindings), false)
	ta.analyzeMetric(comparison, "High Findings", float64(current.HighFindings), float64(previous.HighFindings), false)
	ta.analyzeMetric(comparison, "Pages Crawled", float64(current.PagesCrawled), float64(previous.PagesCrawled), true)
	ta.analyzeMetric(comparison, "Avg Load Time", current.AvgLoadTime, previous.AvgLoadTime, false)
	ta.analyzeMetric(comparison, "Avg LCP", current.AvgLCP, previous.AvgLCP, false)

	// Determine overall direction
	improvements := len(comparison.Improvements)
	regressions := len(comparison.Regressions)

	if improvements > regressions*2 {
		comparison.TrendDirection = "improving"
	} else if regressions > improvements*2 {
		comparison.TrendDirection = "declining"
	} else {
		comparison.TrendDirection = "stable"
	}

	return comparison
}

func (ta *TrendAnalyzer) analyzeMetric(comparison *TrendComparison, name string, current, previous float64, higherIsBetter bool) {
	delta := current - previous
	deltaPercent := 0.0
	if previous != 0 {
		deltaPercent = (delta / previous) * 100
	}

	item := TrendItem{
		Metric:        name,
		CurrentValue:  current,
		PreviousValue: previous,
		Delta:         delta,
		DeltaPercent:  deltaPercent,
	}

	// Determine direction
	if math.Abs(deltaPercent) < ta.significanceThreshold {
		item.Direction = "stable"
		item.IsPositive = true
		comparison.Unchanged = append(comparison.Unchanged, item)
		return
	}

	if delta > 0 {
		item.Direction = "up"
		item.IsPositive = higherIsBetter
	} else {
		item.Direction = "down"
		item.IsPositive = !higherIsBetter
	}

	if item.IsPositive {
		comparison.Improvements = append(comparison.Improvements, item)
	} else {
		comparison.Regressions = append(comparison.Regressions, item)
	}
}

// calculateTrendDirection uses simple linear regression to determine trend
func (ta *TrendAnalyzer) calculateTrendDirection(values []float64) string {
	n := len(values)
	if n < 2 {
		return "unknown"
	}

	// Calculate slope using least squares
	sumX := 0.0
	sumY := 0.0
	sumXY := 0.0
	sumX2 := 0.0

	for i, y := range values {
		x := float64(i)
		sumX += x
		sumY += y
		sumXY += x * y
		sumX2 += x * x
	}

	nf := float64(n)
	denominator := nf*sumX2 - sumX*sumX
	if denominator == 0 {
		return "stable"
	}

	slope := (nf*sumXY - sumX*sumY) / denominator

	// Calculate average value for context
	avgValue := sumY / nf
	slopePercent := 0.0
	if avgValue != 0 {
		slopePercent = (slope / avgValue) * 100
	}

	// Classify based on slope significance
	if slopePercent > ta.significanceThreshold {
		return "improving"
	} else if slopePercent < -ta.significanceThreshold {
		return "declining"
	}
	return "stable"
}

// GenerateTrendFindings generates findings based on trend analysis
func GenerateTrendFindings(comparison *TrendComparison) []RawFinding {
	var findings []RawFinding

	if comparison == nil || comparison.Previous == nil {
		return findings
	}

	// Check for significant health score decline
	if comparison.HealthDelta < -10 {
		findings = append(findings, RawFinding{
			Category:    "trending",
			Code:        "health_declining",
			Severity:    "high",
			Title:       "Site health score has declined significantly",
			Description: "Health score dropped by more than 10 points since last audit.",
			Evidence: map[string]interface{}{
				"current":  comparison.Current.HealthScore,
				"previous": comparison.Previous.HealthScore,
				"delta":    comparison.HealthDelta,
			},
			AffectedCount: 1,
			ImpactScore:   8,
			EffortScore:   5,
		})
	}

	// Check for significant increase in critical findings
	criticalIncrease := comparison.Current.CriticalFindings - comparison.Previous.CriticalFindings
	if criticalIncrease > 0 {
		findings = append(findings, RawFinding{
			Category:    "trending",
			Code:        "new_critical_issues",
			Severity:    "critical",
			Title:       "New critical issues detected since last audit",
			Description: "The number of critical findings has increased.",
			Evidence: map[string]interface{}{
				"new_critical": criticalIncrease,
				"current":      comparison.Current.CriticalFindings,
				"previous":     comparison.Previous.CriticalFindings,
			},
			AffectedCount: criticalIncrease,
			ImpactScore:   10,
			EffortScore:   4,
		})
	}

	// Check for performance regression
	if comparison.Current.AvgLoadTime > 0 && comparison.Previous.AvgLoadTime > 0 {
		loadTimeIncrease := comparison.Current.AvgLoadTime - comparison.Previous.AvgLoadTime
		if loadTimeIncrease > 500 { // 500ms threshold
			findings = append(findings, RawFinding{
				Category:    "trending",
				Code:        "performance_regression",
				Severity:    "high",
				Title:       "Page load times have increased significantly",
				Description: "Average load time increased by more than 500ms since last audit.",
				Evidence: map[string]interface{}{
					"current_ms":  comparison.Current.AvgLoadTime,
					"previous_ms": comparison.Previous.AvgLoadTime,
					"increase_ms": loadTimeIncrease,
				},
				AffectedCount: 1,
				ImpactScore:   7,
				EffortScore:   6,
			})
		}
	}

	// Check for pages lost
	pagesLost := comparison.Previous.PagesCrawled - comparison.Current.PagesCrawled
	if pagesLost > 10 && float64(pagesLost)/float64(comparison.Previous.PagesCrawled) > 0.1 {
		findings = append(findings, RawFinding{
			Category:    "trending",
			Code:        "pages_lost",
			Severity:    "high",
			Title:       "Significant number of pages no longer accessible",
			Description: "More than 10% of pages from the previous audit are no longer reachable.",
			Evidence: map[string]interface{}{
				"pages_lost": pagesLost,
				"current":    comparison.Current.PagesCrawled,
				"previous":   comparison.Previous.PagesCrawled,
			},
			AffectedCount: pagesLost,
			ImpactScore:   8,
			EffortScore:   5,
		})
	}

	return findings
}

// CalculateVelocity calculates the rate of change for a metric over time
func CalculateVelocity(snapshots []RunSnapshot, metric func(RunSnapshot) float64) float64 {
	if len(snapshots) < 2 {
		return 0
	}

	// Calculate average change per day
	first := snapshots[0]
	last := snapshots[len(snapshots)-1]

	daysDiff := last.CreatedAt.Sub(first.CreatedAt).Hours() / 24
	if daysDiff == 0 {
		return 0
	}

	valueDiff := metric(last) - metric(first)
	return valueDiff / daysDiff
}

// ProjectFuture projects a metric value into the future
func ProjectFuture(snapshots []RunSnapshot, metric func(RunSnapshot) float64, days int) float64 {
	if len(snapshots) < 2 {
		return metric(snapshots[len(snapshots)-1])
	}

	velocity := CalculateVelocity(snapshots, metric)
	currentValue := metric(snapshots[len(snapshots)-1])

	return currentValue + (velocity * float64(days))
}
