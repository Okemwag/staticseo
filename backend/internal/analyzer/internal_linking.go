package analyzer

// AnalyzeInternalLinking generates internal linking findings
func AnalyzeInternalLinking(pages []PageResult, links []LinkResult) []RawFinding {
	var findings []RawFinding

	// Build incoming link count map
	incomingLinks := make(map[string]int)
	for _, link := range links {
		incomingLinks[link.ToURL]++
	}

	// Find orphan pages (no incoming links)
	orphanPages := []string{}
	for _, page := range pages {
		if page.StatusCode == 200 && page.Depth > 0 {
			if incomingLinks[page.URL] == 0 {
				orphanPages = append(orphanPages, page.URL)
			}
		}
	}

	if len(orphanPages) > 0 {
		findings = append(findings, RawFinding{
			Category:      "internal_linking",
			Code:          "orphan_pages",
			Severity:      getSeverity(len(orphanPages), len(pages)),
			Title:         "Orphan pages with no internal links",
			Description:   "Pages with no incoming internal links are harder for search engines to discover and may receive less authority.",
			Evidence:      map[string]interface{}{"incoming_links": 0},
			AffectedCount: len(orphanPages),
			SampleURLs:    getSampleURLs(orphanPages, 5),
			ImpactScore:   7,
			EffortScore:   4,
		})
	}

	// Find pages with very deep link depth
	deepPages := []string{}
	for _, page := range pages {
		if page.Depth > 4 { // More than 4 clicks from homepage
			deepPages = append(deepPages, page.URL)
		}
	}

	if len(deepPages) > 0 {
		findings = append(findings, RawFinding{
			Category:      "internal_linking",
			Code:          "deep_pages",
			Severity:      "medium",
			Title:         "Pages buried deep in site structure",
			Description:   "Pages requiring many clicks to reach may not be crawled efficiently and have reduced authority.",
			Evidence:      map[string]interface{}{"min_depth": 4},
			AffectedCount: len(deepPages),
			SampleURLs:    getSampleURLs(deepPages, 5),
			ImpactScore:   6,
			EffortScore:   5,
		})
	}

	return findings
}
