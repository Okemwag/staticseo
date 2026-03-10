package analyzer

// ImageResult represents image data extracted from a page
type ImageResult struct {
	URL     string
	PageURL string
	Alt     string
	Src     string
}

// AnalyzeImages generates image alt text findings
func AnalyzeImages(images []ImageResult) []RawFinding {
	var findings []RawFinding

	missingAlt := []string{}
	pagesMissingAlt := make(map[string]int)

	for _, img := range images {
		if img.Alt == "" {
			missingAlt = append(missingAlt, img.Src)
			pagesMissingAlt[img.PageURL]++
		}
	}

	// Get unique pages with missing alt
	pagesWithMissingAlt := []string{}
	for pageURL := range pagesMissingAlt {
		pagesWithMissingAlt = append(pagesWithMissingAlt, pageURL)
	}

	if len(missingAlt) > 0 {
		findings = append(findings, RawFinding{
			Category:      "accessibility",
			Code:          "missing_image_alt",
			Severity:      getSeverity(len(pagesWithMissingAlt), len(pagesMissingAlt)+1),
			Title:         "Images missing alt text",
			Description:   "Alt text improves accessibility and helps search engines understand image content.",
			Evidence:      map[string]interface{}{"total_images_missing_alt": len(missingAlt)},
			AffectedCount: len(pagesWithMissingAlt),
			SampleURLs:    getSampleURLs(pagesWithMissingAlt, 5),
			ImpactScore:   6,
			EffortScore:   2,
		})
	}

	// Check for generic alt text
	genericAltImages := []string{}
	genericPatterns := []string{"image", "photo", "picture", "img", "untitled"}

	for _, img := range images {
		if img.Alt != "" {
			altLower := img.Alt
			for _, pattern := range genericPatterns {
				if altLower == pattern {
					genericAltImages = append(genericAltImages, img.PageURL)
					break
				}
			}
		}
	}

	if len(genericAltImages) > 0 {
		// Get unique pages
		uniquePages := make(map[string]bool)
		for _, url := range genericAltImages {
			uniquePages[url] = true
		}
		pages := []string{}
		for url := range uniquePages {
			pages = append(pages, url)
		}

		findings = append(findings, RawFinding{
			Category:      "accessibility",
			Code:          "generic_image_alt",
			Severity:      "low",
			Title:         "Images with generic alt text",
			Description:   "Alt text like 'image' or 'photo' doesn't describe the actual content.",
			Evidence:      map[string]interface{}{"generic_patterns": genericPatterns},
			AffectedCount: len(pages),
			SampleURLs:    getSampleURLs(pages, 5),
			ImpactScore:   3,
			EffortScore:   2,
		})
	}

	return findings
}
