package analyzer

import (
	"strings"
)

// AnalyzeCanonical generates canonical and duplicate content findings
func AnalyzeCanonical(pages []PageResult) []RawFinding {
	var findings []RawFinding

	// Check for missing canonicals
	missingCanonical := []string{}
	for _, page := range pages {
		if page.StatusCode == 200 && page.CanonicalURL == "" {
			missingCanonical = append(missingCanonical, page.URL)
		}
	}

	if len(missingCanonical) > 0 {
		findings = append(findings, RawFinding{
			Category:      "canonicalization",
			Code:          "missing_canonical",
			Severity:      "medium",
			Title:         "Pages missing canonical tags",
			Description:   "Canonical tags help search engines understand the preferred version of a page.",
			Evidence:      map[string]interface{}{"missing": "canonical link tag"},
			AffectedCount: len(missingCanonical),
			SampleURLs:    getSampleURLs(missingCanonical, 5),
			ImpactScore:   6,
			EffortScore:   2,
		})
	}

	// Check for self-referential canonicals pointing to different URLs
	wrongCanonical := []string{}
	for _, page := range pages {
		if page.CanonicalURL != "" && !strings.EqualFold(normalizeForComparison(page.URL), normalizeForComparison(page.CanonicalURL)) {
			wrongCanonical = append(wrongCanonical, page.URL)
		}
	}

	if len(wrongCanonical) > 0 {
		findings = append(findings, RawFinding{
			Category:      "canonicalization",
			Code:          "canonical_mismatch",
			Severity:      "high",
			Title:         "Canonical URLs pointing to different pages",
			Description:   "Pages with canonical tags pointing to different URLs may not be indexed correctly.",
			Evidence:      map[string]interface{}{"type": "canonical mismatch"},
			AffectedCount: len(wrongCanonical),
			SampleURLs:    getSampleURLs(wrongCanonical, 5),
			ImpactScore:   8,
			EffortScore:   3,
		})
	}

	// Check for duplicate content (same HTML hash)
	htmlHashes := make(map[string][]string)
	for _, page := range pages {
		if page.StatusCode == 200 && page.HTMLHash != "" {
			htmlHashes[page.HTMLHash] = append(htmlHashes[page.HTMLHash], page.URL)
		}
	}

	duplicateURLs := []string{}
	for hash, urls := range htmlHashes {
		if len(urls) > 1 && hash != "" {
			duplicateURLs = append(duplicateURLs, urls...)
		}
	}

	if len(duplicateURLs) > 0 {
		findings = append(findings, RawFinding{
			Category:      "canonicalization",
			Code:          "duplicate_content",
			Severity:      "medium",
			Title:         "Duplicate content detected",
			Description:   "Multiple URLs serving identical or very similar content can split ranking signals.",
			Evidence:      map[string]interface{}{"duplicate_groups": len(htmlHashes)},
			AffectedCount: len(duplicateURLs),
			SampleURLs:    getSampleURLs(duplicateURLs, 5),
			ImpactScore:   7,
			EffortScore:   4,
		})
	}

	return findings
}

func normalizeForComparison(url string) string {
	// Remove trailing slash and convert to lowercase for comparison
	url = strings.ToLower(url)
	url = strings.TrimSuffix(url, "/")
	return url
}
