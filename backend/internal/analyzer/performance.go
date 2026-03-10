package analyzer

// AnalyzePerformance generates Core Web Vitals findings
func AnalyzePerformance(metrics []MetricsResult, pages []PageResult) []RawFinding {
	var findings []RawFinding

	// Check LCP (Largest Contentful Paint)
	slowLCP := []string{}
	for _, metric := range metrics {
		if metric.LCP > 2500 { // > 2.5s is poor
			slowLCP = append(slowLCP, metric.URL)
		}
	}

	if len(slowLCP) > 0 {
		findings = append(findings, RawFinding{
			Category:      "performance",
			Code:          "slow_lcp",
			Severity:      getSeverity(len(slowLCP), len(pages)),
			Title:         "Slow Largest Contentful Paint (LCP)",
			Description:   "LCP measures loading performance. For good user experience, LCP should occur within 2.5 seconds.",
			Evidence:      map[string]interface{}{"threshold": "2.5s", "metric": "LCP"},
			AffectedCount: len(slowLCP),
			SampleURLs:    getSampleURLs(slowLCP, 5),
			ImpactScore:   8,
			EffortScore:   6,
		})
	}

	// Check CLS (Cumulative Layout Shift)
	highCLS := []string{}
	for _, metric := range metrics {
		if metric.CLS > 0.1 { // > 0.1 is poor
			highCLS = append(highCLS, metric.URL)
		}
	}

	if len(highCLS) > 0 {
		findings = append(findings, RawFinding{
			Category:      "performance",
			Code:          "high_cls",
			Severity:      getSeverity(len(highCLS), len(pages)),
			Title:         "High Cumulative Layout Shift (CLS)",
			Description:   "CLS measures visual stability. Pages should maintain a CLS of less than 0.1 for good UX.",
			Evidence:      map[string]interface{}{"threshold": "0.1", "metric": "CLS"},
			AffectedCount: len(highCLS),
			SampleURLs:    getSampleURLs(highCLS, 5),
			ImpactScore:   7,
			EffortScore:   5,
		})
	}

	// Check INP (Interaction to Next Paint)
	slowINP := []string{}
	for _, metric := range metrics {
		if metric.INP > 200 { // > 200ms is poor
			slowINP = append(slowINP, metric.URL)
		}
	}

	if len(slowINP) > 0 {
		findings = append(findings, RawFinding{
			Category:      "performance",
			Code:          "slow_inp",
			Severity:      "medium",
			Title:         "Slow Interaction to Next Paint (INP)",
			Description:   "INP measures responsiveness. Good pages respond to interactions within 200ms.",
			Evidence:      map[string]interface{}{"threshold": "200ms", "metric": "INP"},
			AffectedCount: len(slowINP),
			SampleURLs:    getSampleURLs(slowINP, 5),
			ImpactScore:   6,
			EffortScore:   5,
		})
	}

	// Check overall Lighthouse score
	lowScores := []string{}
	for _, metric := range metrics {
		if metric.LighthouseScore < 50 { // < 50 is poor
			lowScores = append(lowScores, metric.URL)
		}
	}

	if len(lowScores) > 0 {
		findings = append(findings, RawFinding{
			Category:      "performance",
			Code:          "low_lighthouse_score",
			Severity:      "high",
			Title:         "Low Lighthouse performance scores",
			Description:   "Overall performance scores below 50 indicate significant optimization opportunities.",
			Evidence:      map[string]interface{}{"threshold": 50, "metric": "Lighthouse Score"},
			AffectedCount: len(lowScores),
			SampleURLs:    getSampleURLs(lowScores, 5),
			ImpactScore:   7,
			EffortScore:   7,
		})
	}

	return findings
}
