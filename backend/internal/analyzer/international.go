package analyzer

import (
	"net/url"
	"strings"
)

// HreflangEntry represents an hreflang tag on a page
type HreflangEntry struct {
	PageURL    string
	Lang       string
	Href       string
	IsXDefault bool
}

// ExternalLinkResult represents an external link
type ExternalLinkResult struct {
	FromURL    string
	ToURL      string
	Rel        string
	StatusCode int
}

// AnalyzeHreflang generates hreflang findings for international sites
func AnalyzeHreflang(entries []HreflangEntry, pages []PageResult) []RawFinding {
	var findings []RawFinding

	if len(entries) == 0 {
		// No hreflang tags found - might be fine for non-international sites
		return findings
	}

	// Check for missing self-references
	selfRefMissing := []string{}
	invalidLangCodes := []string{}

	pageHreflang := make(map[string][]HreflangEntry)
	for _, entry := range entries {
		pageHreflang[entry.PageURL] = append(pageHreflang[entry.PageURL], entry)
	}

	validLangCodes := map[string]bool{
		"en": true, "es": true, "fr": true, "de": true, "it": true, "pt": true,
		"ru": true, "ja": true, "zh": true, "ko": true, "ar": true, "nl": true,
		"pl": true, "tr": true, "sv": true, "da": true, "fi": true, "no": true,
		"x-default": true,
	}

	for pageURL, tags := range pageHreflang {
		hasSelfRef := false
		for _, tag := range tags {
			if tag.Href == pageURL {
				hasSelfRef = true
			}

			// Extract base lang code
			langParts := strings.Split(tag.Lang, "-")
			baseLang := strings.ToLower(langParts[0])
			if !validLangCodes[baseLang] && tag.Lang != "x-default" {
				invalidLangCodes = append(invalidLangCodes, pageURL)
			}
		}

		if !hasSelfRef {
			selfRefMissing = append(selfRefMissing, pageURL)
		}
	}

	if len(selfRefMissing) > 0 {
		findings = append(findings, RawFinding{
			Category:      "international",
			Code:          "hreflang_missing_self",
			Severity:      "high",
			Title:         "Hreflang tags missing self-reference",
			Description:   "Every page with hreflang should include a self-referencing hreflang tag.",
			Evidence:      map[string]interface{}{"type": "missing self-reference"},
			AffectedCount: len(selfRefMissing),
			SampleURLs:    getSampleURLs(selfRefMissing, 5),
			ImpactScore:   7,
			EffortScore:   2,
		})
	}

	if len(invalidLangCodes) > 0 {
		findings = append(findings, RawFinding{
			Category:      "international",
			Code:          "hreflang_invalid_lang",
			Severity:      "medium",
			Title:         "Invalid hreflang language codes",
			Description:   "Hreflang tags contain language codes that may not be recognized by search engines.",
			Evidence:      map[string]interface{}{"type": "invalid ISO 639-1 code"},
			AffectedCount: len(invalidLangCodes),
			SampleURLs:    getSampleURLs(invalidLangCodes, 5),
			ImpactScore:   6,
			EffortScore:   2,
		})
	}

	return findings
}

// AnalyzeExternalLinks generates external link findings
func AnalyzeExternalLinks(links []ExternalLinkResult, baseDomain string) []RawFinding {
	var findings []RawFinding

	brokenExternal := []string{}
	nofollowedLinks := []string{}
	externalLinkPages := make(map[string]int)

	for _, link := range links {
		// Check if external
		linkURL, err := url.Parse(link.ToURL)
		if err != nil {
			continue
		}

		if !strings.Contains(linkURL.Host, baseDomain) {
			externalLinkPages[link.FromURL]++

			if link.StatusCode >= 400 {
				brokenExternal = append(brokenExternal, link.ToURL)
			}

			if strings.Contains(strings.ToLower(link.Rel), "nofollow") {
				nofollowedLinks = append(nofollowedLinks, link.FromURL)
			}
		}
	}

	if len(brokenExternal) > 0 {
		findings = append(findings, RawFinding{
			Category:      "links",
			Code:          "broken_external_links",
			Severity:      "medium",
			Title:         "Broken external links",
			Description:   "Linking to broken external pages creates a poor user experience.",
			Evidence:      map[string]interface{}{"type": "4xx/5xx status"},
			AffectedCount: len(brokenExternal),
			SampleURLs:    getSampleURLs(brokenExternal, 5),
			ImpactScore:   5,
			EffortScore:   3,
		})
	}

	return findings
}
