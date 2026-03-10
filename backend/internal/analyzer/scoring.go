package analyzer

import "math"

// CalculatePriorityScore calculates priority based on impact, effort, and affected count
func CalculatePriorityScore(impactScore, effortScore, affectedCount int) float64 {
	if effortScore == 0 {
		effortScore = 1 // Avoid division by zero
	}

	// Priority = (Impact * AffectedWeight) / Effort
	// Where affected weight increases logarithmically
	affectedWeight := 1.0 + math.Log10(float64(affectedCount+1))

	priority := (float64(impactScore) * affectedWeight) / float64(effortScore)

	// Normalize to 0-100 scale
	return math.Min(priority*10, 100)
}

// GetImpactDescription returns a human-readable impact description
func GetImpactDescription(score int) string {
	if score >= 8 {
		return "High impact - significantly affects rankings and visibility"
	} else if score >= 5 {
		return "Medium impact - moderately affects SEO performance"
	}
	return "Low impact - minor effect on overall performance"
}

// GetEffortDescription returns a human-readable effort description
func GetEffortDescription(score int) string {
	if score >= 7 {
		return "High effort - requires significant development time"
	} else if score >= 4 {
		return "Medium effort - moderate development work needed"
	}
	return "Low effort - quick win, easy to implement"
}
