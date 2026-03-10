package analyzer

// AnalyzeStructuredData generates structured data findings
func AnalyzeStructuredData(structuredData []StructuredDataResult) []RawFinding {
	var findings []RawFinding

	// Check for missing structured data
	missingSD := []string{}
	for _, sd := range structuredData {
		if len(sd.Types) == 0 {
			missingSD = append(missingSD, sd.URL)
		}
	}

	if len(missingSD) > 0 {
		findings = append(findings, RawFinding{
			Category:      "structured_data",
			Code:          "missing_structured_data",
			Severity:      "medium",
			Title:         "Pages missing structured data",
			Description:   "Structured data helps search engines understand page content and can enable rich results.",
			Evidence:      map[string]interface{}{"types_found": 0},
			AffectedCount: len(missingSD),
			SampleURLs:    getSampleURLs(missingSD, 5),
			ImpactScore:   5,
			EffortScore:   4,
		})
	}

	// Check for invalid structured data
	invalidSD := []string{}
	for _, sd := range structuredData {
		if len(sd.Types) > 0 && !sd.Valid {
			invalidSD = append(invalidSD, sd.URL)
		}
	}

	if len(invalidSD) > 0 {
		findings = append(findings, RawFinding{
			Category:      "structured_data",
			Code:          "invalid_structured_data",
			Severity:      "high",
			Title:         "Invalid structured data detected",
			Description:   "Structured data with validation errors may not be processed correctly by search engines.",
			Evidence:      map[string]interface{}{"validation": "failed"},
			AffectedCount: len(invalidSD),
			SampleURLs:    getSampleURLs(invalidSD, 5),
			ImpactScore:   7,
			EffortScore:   3,
		})
	}

	return findings
}
