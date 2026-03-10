package reports

import (
	"bytes"
	"context"
	"fmt"
	"html/template"
	"os"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

// Generator generates HTML reports
type Generator struct {
	logger *zap.Logger
}

// NewGenerator creates a new report generator
func NewGenerator(logger *zap.Logger) *Generator {
	return &Generator{
		logger: logger,
	}
}

// Finding represents a finding for report generation
type Finding struct {
	ID            uuid.UUID
	Title         string
	Description   string
	Category      string
	Severity      string
	AffectedCount int
	PriorityScore float64
}

// Recommendation represents a recommendation for report generation
type Recommendation struct {
	ID            uuid.UUID
	Title         string
	Rationale     string
	Steps         []string
	PriorityScore float64
}

// ReportData contains all data for report generation
type ReportData struct {
	RunID           uuid.UUID
	SiteName        string
	CompletedAt     string
	Findings        []*Finding
	Recommendations []*Recommendation
	HealthScores    HealthScores
	// Additional metrics
	URLsDiscovered  int
	PagesCrawled    int
	CriticalIssues  int
	TotalFindings   int
	OverallScore    int
}

// HealthScores contains category health scores
type HealthScores struct {
	Crawlability    int
	Indexability    int
	Performance     int
	StructuredData  int
	InternalLinking int
}

// GenerateHTML generates an HTML report using the modern template
func (g *Generator) GenerateHTML(ctx context.Context, data *ReportData) ([]byte, error) {
	// Read the template file
	tmplContent, err := os.ReadFile("internal/reports/templates/modern-report.html")
	if err != nil {
		g.logger.Error("failed to read template", zap.Error(err))
		// Fallback to embedded template if file not found
		return g.generateFallbackHTML(data)
	}

	funcMap := template.FuncMap{
		"scoreClass": func(score int) string {
			if score >= 80 {
				return "excellent"
			} else if score >= 60 {
				return "good"
			} else if score >= 40 {
				return "fair"
			}
			return "poor"
		},
		"scoreStatus": func(score int) string {
			if score >= 80 {
				return "Excellent"
			} else if score >= 60 {
				return "Good"
			} else if score >= 40 {
				return "Needs Improvement"
			}
			return "Critical"
		},
	}

	t, err := template.New("report").Funcs(funcMap).Parse(string(tmplContent))
	if err != nil {
		g.logger.Error("failed to parse template", zap.Error(err))
		return g.generateFallbackHTML(data)
	}

	var buf bytes.Buffer
	if err := t.Execute(&buf, data); err != nil {
		g.logger.Error("failed to execute template", zap.Error(err))
		return nil, err
	}

	return buf.Bytes(), nil
}

func (g *Generator) generateFallbackHTML(data *ReportData) ([]byte, error) {
	// Simple fallback template
	html := fmt.Sprintf(`<!DOCTYPE html>
<html>
<head><title>SEO Report - %s</title></head>
<body style="font-family: Arial; padding: 40px;">
<h1>SEO Audit Report</h1>
<p><strong>Site:</strong> %s</p>
<p><strong>Completed:</strong> %s</p>
<p><strong>Findings:</strong> %d</p>
</body>
</html>`, data.SiteName, data.SiteName, data.CompletedAt, len(data.Findings))
	return []byte(html), nil
}

// CalculateHealthScores calculates health scores from findings
func CalculateHealthScores(findings []*Finding) HealthScores {
	scores := HealthScores{
		Crawlability:    100,
		Indexability:    100,
		Performance:     100,
		StructuredData:  100,
		InternalLinking: 100,
	}

	for _, f := range findings {
		deduction := 0
		switch f.Severity {
		case "critical":
			deduction = 15
		case "high":
			deduction = 10
		case "medium":
			deduction = 5
		case "low":
			deduction = 2
		}

		switch f.Category {
		case "crawlability":
			scores.Crawlability -= deduction
		case "canonicalization":
			scores.Indexability -= deduction
		case "performance":
			scores.Performance -= deduction
		case "structured_data":
			scores.StructuredData -= deduction
		case "internal_linking":
			scores.InternalLinking -= deduction
		}
	}

	// Ensure scores don't go below 0
	if scores.Crawlability < 0 {
		scores.Crawlability = 0
	}
	if scores.Indexability < 0 {
		scores.Indexability = 0
	}
	if scores.Performance < 0 {
		scores.Performance = 0
	}
	if scores.StructuredData < 0 {
		scores.StructuredData = 0
	}
	if scores.InternalLinking < 0 {
		scores.InternalLinking = 0
	}

	return scores
}
