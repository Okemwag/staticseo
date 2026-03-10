package analyzer

import (
	"strings"
	"time"
)

// FreshnessResult contains content freshness data
type FreshnessResult struct {
	URL             string
	LastModified    time.Time
	DateInURL       time.Time
	DaysSinceUpdate int
	HasTimestamp    bool
}

// AnalyzeContentFreshness generates content freshness findings
func AnalyzeContentFreshness(freshnessData []FreshnessResult, pages []PageResult) []RawFinding {
	var findings []RawFinding

	now := time.Now()
	staleContent := []string{}
	veryStaleContent := []string{}

	for _, fresh := range freshnessData {
		if fresh.HasTimestamp && !fresh.LastModified.IsZero() {
			daysSince := int(now.Sub(fresh.LastModified).Hours() / 24)

			if daysSince > 730 { // > 2 years
				veryStaleContent = append(veryStaleContent, fresh.URL)
			} else if daysSince > 365 { // > 1 year
				staleContent = append(staleContent, fresh.URL)
			}
		}
	}

	if len(veryStaleContent) > 0 {
		findings = append(findings, RawFinding{
			Category:      "content_quality",
			Code:          "very_stale_content",
			Severity:      "high",
			Title:         "Content not updated in over 2 years",
			Description:   "Very old content may be seen as less relevant. Consider updating or archiving.",
			Evidence:      map[string]interface{}{"threshold_years": 2},
			AffectedCount: len(veryStaleContent),
			SampleURLs:    getSampleURLs(veryStaleContent, 5),
			ImpactScore:   7,
			EffortScore:   6,
		})
	}

	if len(staleContent) > 0 {
		findings = append(findings, RawFinding{
			Category:      "content_quality",
			Code:          "stale_content",
			Severity:      "medium",
			Title:         "Content not updated in over 1 year",
			Description:   "Consider reviewing and refreshing older content to maintain relevance.",
			Evidence:      map[string]interface{}{"threshold_years": 1},
			AffectedCount: len(staleContent),
			SampleURLs:    getSampleURLs(staleContent, 5),
			ImpactScore:   5,
			EffortScore:   5,
		})
	}

	return findings
}

// AnalyzeDuplicateMetaDescriptions generates duplicate meta description findings
func AnalyzeDuplicateMetaDescriptions(pages []PageResult) []RawFinding {
	var findings []RawFinding

	// Group pages by meta description
	metaGroups := make(map[string][]string)
	for _, page := range pages {
		if page.StatusCode == 200 && page.MetaDescription != "" {
			normalized := strings.TrimSpace(strings.ToLower(page.MetaDescription))
			metaGroups[normalized] = append(metaGroups[normalized], page.URL)
		}
	}

	// Find duplicates
	duplicateURLs := []string{}
	duplicateGroups := 0
	for _, urls := range metaGroups {
		if len(urls) > 1 {
			duplicateGroups++
			duplicateURLs = append(duplicateURLs, urls...)
		}
	}

	if len(duplicateURLs) > 0 {
		findings = append(findings, RawFinding{
			Category:      "on_page",
			Code:          "duplicate_meta_description",
			Severity:      "high",
			Title:         "Pages with duplicate meta descriptions",
			Description:   "Each page should have a unique meta description to improve CTR in search results.",
			Evidence:      map[string]interface{}{"duplicate_groups": duplicateGroups},
			AffectedCount: len(duplicateURLs),
			SampleURLs:    getSampleURLs(duplicateURLs, 5),
			ImpactScore:   7,
			EffortScore:   2,
		})
	}

	return findings
}

// MixedContentResult contains mixed content detection data
type MixedContentResult struct {
	PageURL       string
	MixedElements []MixedElement
}

// MixedElement represents a mixed content element
type MixedElement struct {
	Type string // "image", "script", "stylesheet", "iframe"
	URL  string
}

// AnalyzeMixedContent generates HTTPS mixed content findings
func AnalyzeMixedContent(mixedResults []MixedContentResult) []RawFinding {
	var findings []RawFinding

	pagesWithMixed := []string{}
	totalElements := 0

	for _, result := range mixedResults {
		if len(result.MixedElements) > 0 {
			pagesWithMixed = append(pagesWithMixed, result.PageURL)
			totalElements += len(result.MixedElements)
		}
	}

	if len(pagesWithMixed) > 0 {
		findings = append(findings, RawFinding{
			Category:      "security",
			Code:          "mixed_content",
			Severity:      "critical",
			Title:         "HTTPS pages loading insecure HTTP resources",
			Description:   "Mixed content triggers browser warnings and breaks the security of HTTPS.",
			Evidence:      map[string]interface{}{"total_mixed_elements": totalElements},
			AffectedCount: len(pagesWithMixed),
			SampleURLs:    getSampleURLs(pagesWithMixed, 5),
			ImpactScore:   9,
			EffortScore:   3,
		})
	}

	return findings
}

// ContentGapResult contains content gap analysis data
type ContentGapResult struct {
	URL             string
	MissingElements []string
	SEOScore        float64
}

// AnalyzeContentGaps generates content gap findings
func AnalyzeContentGaps(pages []PageResult) []RawFinding {
	var findings []RawFinding

	// Check for pages missing multiple SEO elements
	poorlyOptimized := []string{}

	for _, page := range pages {
		if page.StatusCode != 200 {
			continue
		}

		missingCount := 0
		if page.Title == "" {
			missingCount++
		}
		if page.MetaDescription == "" {
			missingCount++
		}
		if page.H1 == "" {
			missingCount++
		}
		if page.CanonicalURL == "" {
			missingCount++
		}

		// Pages missing 3+ elements are poorly optimized
		if missingCount >= 3 {
			poorlyOptimized = append(poorlyOptimized, page.URL)
		}
	}

	if len(poorlyOptimized) > 0 {
		findings = append(findings, RawFinding{
			Category:      "on_page",
			Code:          "poorly_optimized_pages",
			Severity:      "high",
			Title:         "Pages missing multiple SEO elements",
			Description:   "These pages are missing title, meta description, H1, or canonical tags.",
			Evidence:      map[string]interface{}{"missing_elements": "3+"},
			AffectedCount: len(poorlyOptimized),
			SampleURLs:    getSampleURLs(poorlyOptimized, 5),
			ImpactScore:   8,
			EffortScore:   3,
		})
	}

	return findings
}
