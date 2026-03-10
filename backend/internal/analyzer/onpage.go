package analyzer

import (
	"unicode/utf8"
)

// AnalyzeOnPage generates title, meta description, and H1 findings
func AnalyzeOnPage(pages []PageResult) []RawFinding {
	var findings []RawFinding

	// Check title length issues
	shortTitles := []string{}
	longTitles := []string{}
	missingTitles := []string{}
	duplicateTitles := make(map[string][]string)

	for _, page := range pages {
		if page.StatusCode != 200 {
			continue
		}

		titleLen := utf8.RuneCountInString(page.Title)

		if page.Title == "" {
			missingTitles = append(missingTitles, page.URL)
		} else if titleLen < 30 {
			shortTitles = append(shortTitles, page.URL)
		} else if titleLen > 60 {
			longTitles = append(longTitles, page.URL)
		}

		// Track duplicate titles
		if page.Title != "" {
			duplicateTitles[page.Title] = append(duplicateTitles[page.Title], page.URL)
		}
	}

	if len(missingTitles) > 0 {
		findings = append(findings, RawFinding{
			Category:      "on_page",
			Code:          "missing_title",
			Severity:      "critical",
			Title:         "Pages missing title tags",
			Description:   "Title tags are crucial for SEO. Pages without titles will display poorly in search results.",
			Evidence:      map[string]interface{}{"type": "missing title tag"},
			AffectedCount: len(missingTitles),
			SampleURLs:    getSampleURLs(missingTitles, 5),
			ImpactScore:   9,
			EffortScore:   1,
		})
	}

	if len(shortTitles) > 0 {
		findings = append(findings, RawFinding{
			Category:      "on_page",
			Code:          "short_title",
			Severity:      "medium",
			Title:         "Pages with short title tags (< 30 characters)",
			Description:   "Short titles may not fully describe page content and underutilize valuable SERP real estate.",
			Evidence:      map[string]interface{}{"min_length": 30},
			AffectedCount: len(shortTitles),
			SampleURLs:    getSampleURLs(shortTitles, 5),
			ImpactScore:   5,
			EffortScore:   1,
		})
	}

	if len(longTitles) > 0 {
		findings = append(findings, RawFinding{
			Category:      "on_page",
			Code:          "long_title",
			Severity:      "low",
			Title:         "Pages with long title tags (> 60 characters)",
			Description:   "Long titles may be truncated in search results, hiding important keywords.",
			Evidence:      map[string]interface{}{"max_length": 60},
			AffectedCount: len(longTitles),
			SampleURLs:    getSampleURLs(longTitles, 5),
			ImpactScore:   3,
			EffortScore:   1,
		})
	}

	// Check for duplicate titles
	duplicateURLs := []string{}
	for _, urls := range duplicateTitles {
		if len(urls) > 1 {
			duplicateURLs = append(duplicateURLs, urls...)
		}
	}

	if len(duplicateURLs) > 0 {
		findings = append(findings, RawFinding{
			Category:      "on_page",
			Code:          "duplicate_title",
			Severity:      "high",
			Title:         "Pages with duplicate title tags",
			Description:   "Duplicate titles confuse search engines and compete for the same keywords.",
			Evidence:      map[string]interface{}{"type": "duplicate titles"},
			AffectedCount: len(duplicateURLs),
			SampleURLs:    getSampleURLs(duplicateURLs, 5),
			ImpactScore:   7,
			EffortScore:   2,
		})
	}

	// Check meta description issues
	missingMeta := []string{}
	shortMeta := []string{}
	longMeta := []string{}

	for _, page := range pages {
		if page.StatusCode != 200 {
			continue
		}

		metaLen := utf8.RuneCountInString(page.MetaDescription)

		if page.MetaDescription == "" {
			missingMeta = append(missingMeta, page.URL)
		} else if metaLen < 70 {
			shortMeta = append(shortMeta, page.URL)
		} else if metaLen > 160 {
			longMeta = append(longMeta, page.URL)
		}
	}

	if len(missingMeta) > 0 {
		findings = append(findings, RawFinding{
			Category:      "on_page",
			Code:          "missing_meta_description",
			Severity:      "high",
			Title:         "Pages missing meta descriptions",
			Description:   "Meta descriptions help improve click-through rates from search results.",
			Evidence:      map[string]interface{}{"type": "missing meta description"},
			AffectedCount: len(missingMeta),
			SampleURLs:    getSampleURLs(missingMeta, 5),
			ImpactScore:   7,
			EffortScore:   1,
		})
	}

	if len(shortMeta) > 0 {
		findings = append(findings, RawFinding{
			Category:      "on_page",
			Code:          "short_meta_description",
			Severity:      "low",
			Title:         "Pages with short meta descriptions (< 70 characters)",
			Description:   "Short meta descriptions don't fully utilize the available SERP space.",
			Evidence:      map[string]interface{}{"min_length": 70},
			AffectedCount: len(shortMeta),
			SampleURLs:    getSampleURLs(shortMeta, 5),
			ImpactScore:   3,
			EffortScore:   1,
		})
	}

	if len(longMeta) > 0 {
		findings = append(findings, RawFinding{
			Category:      "on_page",
			Code:          "long_meta_description",
			Severity:      "low",
			Title:         "Pages with long meta descriptions (> 160 characters)",
			Description:   "Long meta descriptions will be truncated in search results.",
			Evidence:      map[string]interface{}{"max_length": 160},
			AffectedCount: len(longMeta),
			SampleURLs:    getSampleURLs(longMeta, 5),
			ImpactScore:   2,
			EffortScore:   1,
		})
	}

	return findings
}

// AnalyzeH1Tags generates H1-related findings
func AnalyzeH1Tags(pages []PageResult, h1Data map[string][]string) []RawFinding {
	var findings []RawFinding

	missingH1 := []string{}
	multipleH1 := []string{}

	for _, page := range pages {
		if page.StatusCode != 200 {
			continue
		}

		h1List := h1Data[page.URL]

		if len(h1List) == 0 {
			missingH1 = append(missingH1, page.URL)
		} else if len(h1List) > 1 {
			multipleH1 = append(multipleH1, page.URL)
		}
	}

	if len(missingH1) > 0 {
		findings = append(findings, RawFinding{
			Category:      "on_page",
			Code:          "missing_h1",
			Severity:      "high",
			Title:         "Pages missing H1 heading",
			Description:   "Every page should have exactly one H1 tag that describes the main content.",
			Evidence:      map[string]interface{}{"type": "missing H1"},
			AffectedCount: len(missingH1),
			SampleURLs:    getSampleURLs(missingH1, 5),
			ImpactScore:   7,
			EffortScore:   1,
		})
	}

	if len(multipleH1) > 0 {
		findings = append(findings, RawFinding{
			Category:      "on_page",
			Code:          "multiple_h1",
			Severity:      "medium",
			Title:         "Pages with multiple H1 headings",
			Description:   "Having multiple H1s can confuse search engines about the main topic of the page.",
			Evidence:      map[string]interface{}{"type": "multiple H1 tags"},
			AffectedCount: len(multipleH1),
			SampleURLs:    getSampleURLs(multipleH1, 5),
			ImpactScore:   5,
			EffortScore:   2,
		})
	}

	return findings
}
