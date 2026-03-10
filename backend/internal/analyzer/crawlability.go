package analyzer

import (
	"strings"
)

// AnalyzeCrawlability generates crawlability and indexability findings
func AnalyzeCrawlability(pages []PageResult) []RawFinding {
	var findings []RawFinding

	// Check for noindex on pages
	noindexPages := []string{}
	for _, page := range pages {
		if strings.Contains(strings.ToLower(page.RobotsMeta), "noindex") ||
			strings.Contains(strings.ToLower(page.XRobotsTag), "noindex") {
			noindexPages = append(noindexPages, page.URL)
		}
	}

	if len(noindexPages) > 0 {
		findings = append(findings, RawFinding{
			Category:      "crawlability",
			Code:          "noindex_detected",
			Severity:      getSeverity(len(noindexPages), len(pages)),
			Title:         "Pages blocked from indexing with noindex",
			Description:   "Found pages with noindex directive that prevent search engines from indexing them.",
			Evidence:      map[string]interface{}{"type": "noindex Meta tag or X-Robots-Tag header"},
			AffectedCount: len(noindexPages),
			SampleURLs:    getSampleURLs(noindexPages, 5),
			ImpactScore:   9,
			EffortScore:   2,
		})
	}

	// Check for 404 errors
	notFoundPages := []string{}
	for _, page := range pages {
		if page.StatusCode == 404 {
			notFoundPages = append(notFoundPages, page.URL)
		}
	}

	if len(notFoundPages) > 0 {
		findings = append(findings, RawFinding{
			Category:      "crawlability",
			Code:          "404_errors",
			Severity:      getSeverity(len(notFoundPages), len(pages)),
			Title:         "URLs returning 404 Not Found",
			Description:   "Pages that are linked but return 404 errors, wasting crawl budget and creating poor UX.",
			Evidence:      map[string]interface{}{"status_code": 404},
			AffectedCount: len(notFoundPages),
			SampleURLs:    getSampleURLs(notFoundPages, 5),
			ImpactScore:   7,
			EffortScore:   3,
		})
	}

	// Check for redirect chains
	redirectPages := []string{}
	for _, page := range pages {
		if page.StatusCode >= 300 && page.StatusCode < 400 {
			redirectPages = append(redirectPages, page.URL)
		}
	}

	if len(redirectPages) > 0 {
		findings = append(findings, RawFinding{
			Category:      "crawlability",
			Code:          "redirects",
			Severity:      "medium",
			Title:         "Pages with redirects",
			Description:   "Redirects slow down crawling and can dilute link equity if not properly configured.",
			Evidence:      map[string]interface{}{"status_codes": "3xx"},
			AffectedCount: len(redirectPages),
			SampleURLs:    getSampleURLs(redirectPages, 5),
			ImpactScore:   5,
			EffortScore:   4,
		})
	}

	return findings
}

func getSeverity(affected, total int) string {
	ratio := float64(affected) / float64(total)
	if ratio > 0.1 {
		return "critical"
	} else if ratio > 0.05 {
		return "high"
	} else if ratio > 0.01 {
		return "medium"
	}
	return "low"
}

func getSampleURLs(urls []string, limit int) []string {
	if len(urls) <= limit {
		return urls
	}
	return urls[:limit]
}
