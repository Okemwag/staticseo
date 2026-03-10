package renderer

import (
	"context"
	"encoding/json"
	"os/exec"

	"go.uber.org/zap"
)

// LighthouseRunner runs Lighthouse audits
type LighthouseRunner struct {
	logger *zap.Logger
}

// NewLighthouseRunner creates a new Lighthouse runner
func NewLighthouseRunner(logger *zap.Logger) *LighthouseRunner {
	return &LighthouseRunner{
		logger: logger,
	}
}

// LighthouseResult contains Lighthouse audit results
type LighthouseResult struct {
	URL              string
	PerformanceScore int
	LCP              int
	FCP              int
	TTI              int
	TBT              int
	CLS              float64
	SpeedIndex       int
	RawJSON          []byte
}

// RunLighthouse runs a Lighthouse audit on a URL
func (l *LighthouseRunner) RunLighthouse(ctx context.Context, url string) (*LighthouseResult, error) {
	// Run lighthouse CLI
	cmd := exec.CommandContext(ctx, "lighthouse", url,
		"--output=json",
		"--output-path=stdout",
		"--only-categories=performance",
		"--chrome-flags=--headless",
		"--quiet",
	)

	output, err := cmd.Output()
	if err != nil {
		l.logger.Error("lighthouse failed", zap.Error(err), zap.String("url", url))
		return nil, err
	}

	// Parse JSON
	var rawResult map[string]interface{}
	if err := json.Unmarshal(output, &rawResult); err != nil {
		return nil, err
	}

	result := &LighthouseResult{
		URL:     url,
		RawJSON: output,
	}

	// Extract performance score
	if categories, ok := rawResult["categories"].(map[string]interface{}); ok {
		if perf, ok := categories["performance"].(map[string]interface{}); ok {
			if score, ok := perf["score"].(float64); ok {
				result.PerformanceScore = int(score * 100)
			}
		}
	}

	// Extract metrics
	if audits, ok := rawResult["audits"].(map[string]interface{}); ok {
		result.LCP = extractMetric(audits, "largest-contentful-paint")
		result.FCP = extractMetric(audits, "first-contentful-paint")
		result.TTI = extractMetric(audits, "interactive")
		result.TBT = extractMetric(audits, "total-blocking-time")
		result.SpeedIndex = extractMetric(audits, "speed-index")
		result.CLS = extractMetricFloat(audits, "cumulative-layout-shift")
	}

	return result, nil
}

func extractMetric(audits map[string]interface{}, key string) int {
	if audit, ok := audits[key].(map[string]interface{}); ok {
		if numericValue, ok := audit["numericValue"].(float64); ok {
			return int(numericValue)
		}
	}
	return 0
}

func extractMetricFloat(audits map[string]interface{}, key string) float64 {
	if audit, ok := audits[key].(map[string]interface{}); ok {
		if numericValue, ok := audit["numericValue"].(float64); ok {
			return numericValue
		}
	}
	return 0.0
}
