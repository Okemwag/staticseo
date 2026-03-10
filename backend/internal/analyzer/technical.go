package analyzer

import (
	"strings"
)

// TechnicalSEOData contains technical SEO data for analysis
type TechnicalSEOData struct {
	HasSitemap      bool
	SitemapURL      string
	SitemapValid    bool
	SitemapErrors   []string
	SitemapURLCount int
}

// AnalyzeTechnicalSEO generates technical SEO findings
func AnalyzeTechnicalSEO(pages []PageResult, techData *TechnicalSEOData) []RawFinding {
	var findings []RawFinding

	// Check HTTPS/mixed content
	httpPages := []string{}

	for _, page := range pages {
		if page.StatusCode != 200 {
			continue
		}

		if strings.HasPrefix(strings.ToLower(page.URL), "http://") {
			httpPages = append(httpPages, page.URL)
		}
	}

	if len(httpPages) > 0 {
		findings = append(findings, RawFinding{
			Category:      "security",
			Code:          "http_pages",
			Severity:      "critical",
			Title:         "Pages served over insecure HTTP",
			Description:   "HTTPS is a ranking signal. All pages should be served over HTTPS for security and SEO.",
			Evidence:      map[string]interface{}{"protocol": "HTTP"},
			AffectedCount: len(httpPages),
			SampleURLs:    getSampleURLs(httpPages, 5),
			ImpactScore:   9,
			EffortScore:   3,
		})
	}

	// Check sitemap
	if techData != nil {
		if !techData.HasSitemap {
			findings = append(findings, RawFinding{
				Category:      "technical",
				Code:          "missing_sitemap",
				Severity:      "high",
				Title:         "Missing XML sitemap",
				Description:   "An XML sitemap helps search engines discover and index your pages efficiently.",
				Evidence:      map[string]interface{}{"checked_paths": []string{"/sitemap.xml", "/sitemap_index.xml"}},
				AffectedCount: 1,
				SampleURLs:    []string{},
				ImpactScore:   7,
				EffortScore:   2,
			})
		} else if !techData.SitemapValid {
			findings = append(findings, RawFinding{
				Category:      "technical",
				Code:          "invalid_sitemap",
				Severity:      "high",
				Title:         "Invalid XML sitemap format",
				Description:   "Your sitemap contains errors that may prevent proper parsing by search engines.",
				Evidence:      map[string]interface{}{"errors": techData.SitemapErrors},
				AffectedCount: 1,
				SampleURLs:    []string{techData.SitemapURL},
				ImpactScore:   7,
				EffortScore:   3,
			})
		}
	}

	return findings
}

// AnalyzeContent generates content-related findings
func AnalyzeContent(pages []PageResult, contentData map[string]int) []RawFinding {
	var findings []RawFinding

	// Check thin content (< 300 words)
	thinContent := []string{}
	veryThinContent := []string{}

	for url, wordCount := range contentData {
		if wordCount < 100 {
			veryThinContent = append(veryThinContent, url)
		} else if wordCount < 300 {
			thinContent = append(thinContent, url)
		}
	}

	if len(veryThinContent) > 0 {
		findings = append(findings, RawFinding{
			Category:      "content",
			Code:          "very_thin_content",
			Severity:      "high",
			Title:         "Pages with very thin content (< 100 words)",
			Description:   "Pages with less than 100 words may be seen as low-quality by search engines.",
			Evidence:      map[string]interface{}{"word_threshold": 100},
			AffectedCount: len(veryThinContent),
			SampleURLs:    getSampleURLs(veryThinContent, 5),
			ImpactScore:   8,
			EffortScore:   6,
		})
	}

	if len(thinContent) > 0 {
		findings = append(findings, RawFinding{
			Category:      "content",
			Code:          "thin_content",
			Severity:      "medium",
			Title:         "Pages with thin content (100-300 words)",
			Description:   "Pages with less than 300 words may not provide enough value for competitive rankings.",
			Evidence:      map[string]interface{}{"word_threshold": 300},
			AffectedCount: len(thinContent),
			SampleURLs:    getSampleURLs(thinContent, 5),
			ImpactScore:   6,
			EffortScore:   6,
		})
	}

	return findings
}

// CountWords counts words in text content
func CountWords(text string) int {
	text = strings.TrimSpace(text)
	if text == "" {
		return 0
	}

	fields := strings.Fields(text)
	return len(fields)
}
