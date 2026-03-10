package analyzer

import (
	"math"
	"sort"
	"strings"
)

// PageRankResult contains PageRank scores for pages
type PageRankResult struct {
	URL      string
	PageRank float64
	InLinks  int
	OutLinks int
}

// AnchorTextAnalysis contains anchor text diversity metrics
type AnchorTextAnalysis struct {
	URL               string
	UniqueAnchors     int
	TotalLinks        int
	DiversityScore    float64 // 0-1, higher is more diverse
	TopAnchors        []AnchorCount
	ExactMatchCount   int
	PartialMatchCount int
}

// AnchorCount represents anchor text frequency
type AnchorCount struct {
	Text  string
	Count int
}

// LinkEquityAnalyzer performs advanced link analysis
type LinkEquityAnalyzer struct {
	damping    float64
	iterations int
}

// NewLinkEquityAnalyzer creates a new link equity analyzer
func NewLinkEquityAnalyzer() *LinkEquityAnalyzer {
	return &LinkEquityAnalyzer{
		damping:    0.85, // Standard PageRank damping factor
		iterations: 100,  // Number of iterations for convergence
	}
}

// CalculatePageRank computes PageRank scores for all pages
func (lea *LinkEquityAnalyzer) CalculatePageRank(pages []PageResult, links []LinkResult) []PageRankResult {
	// Build page index
	pageIndex := make(map[string]int)
	for i, page := range pages {
		pageIndex[page.URL] = i
	}
	n := len(pages)
	if n == 0 {
		return nil
	}

	// Build adjacency lists
	outLinks := make([][]int, n)
	inLinks := make([][]int, n)
	outLinkCount := make([]int, n)

	for _, link := range links {
		fromIdx, fromOk := pageIndex[link.FromURL]
		toIdx, toOk := pageIndex[link.ToURL]

		if fromOk && toOk && fromIdx != toIdx {
			outLinks[fromIdx] = append(outLinks[fromIdx], toIdx)
			inLinks[toIdx] = append(inLinks[toIdx], fromIdx)
			outLinkCount[fromIdx]++
		}
	}

	// Initialize PageRank scores
	pr := make([]float64, n)
	newPR := make([]float64, n)
	initialScore := 1.0 / float64(n)
	for i := range pr {
		pr[i] = initialScore
	}

	// Power iteration
	for iter := 0; iter < lea.iterations; iter++ {
		danglingSum := 0.0
		for i := 0; i < n; i++ {
			if outLinkCount[i] == 0 {
				danglingSum += pr[i]
			}
		}
		danglingContrib := danglingSum / float64(n)

		for i := 0; i < n; i++ {
			sum := 0.0
			for _, srcIdx := range inLinks[i] {
				if outLinkCount[srcIdx] > 0 {
					sum += pr[srcIdx] / float64(outLinkCount[srcIdx])
				}
			}
			newPR[i] = (1-lea.damping)/float64(n) + lea.damping*(sum+danglingContrib)
		}

		// Check convergence
		maxDiff := 0.0
		for i := 0; i < n; i++ {
			diff := math.Abs(newPR[i] - pr[i])
			if diff > maxDiff {
				maxDiff = diff
			}
			pr[i] = newPR[i]
		}

		if maxDiff < 1e-10 {
			break
		}
	}

	// Normalize to 0-100 scale
	maxPR := 0.0
	for _, score := range pr {
		if score > maxPR {
			maxPR = score
		}
	}

	results := make([]PageRankResult, n)
	for i, page := range pages {
		normalizedPR := 0.0
		if maxPR > 0 {
			normalizedPR = (pr[i] / maxPR) * 100
		}
		results[i] = PageRankResult{
			URL:      page.URL,
			PageRank: normalizedPR,
			InLinks:  len(inLinks[i]),
			OutLinks: outLinkCount[i],
		}
	}

	// Sort by PageRank descending
	sort.Slice(results, func(i, j int) bool {
		return results[i].PageRank > results[j].PageRank
	})

	return results
}

// AnalyzeAnchorTextDiversity analyzes anchor text patterns
func (lea *LinkEquityAnalyzer) AnalyzeAnchorTextDiversity(targetURL string, links []LinkResult) *AnchorTextAnalysis {
	analysis := &AnchorTextAnalysis{
		URL:        targetURL,
		TopAnchors: []AnchorCount{},
	}

	anchorCounts := make(map[string]int)
	for _, link := range links {
		if link.ToURL == targetURL && link.AnchorText != "" {
			anchor := strings.TrimSpace(strings.ToLower(link.AnchorText))
			if anchor != "" {
				anchorCounts[anchor]++
				analysis.TotalLinks++
			}
		}
	}

	analysis.UniqueAnchors = len(anchorCounts)

	// Calculate diversity score (Shannon entropy normalized)
	if analysis.TotalLinks > 0 && analysis.UniqueAnchors > 0 {
		entropy := 0.0
		for _, count := range anchorCounts {
			p := float64(count) / float64(analysis.TotalLinks)
			if p > 0 {
				entropy -= p * math.Log2(p)
			}
		}
		// Normalize by max entropy (log2 of unique anchors)
		maxEntropy := math.Log2(float64(analysis.UniqueAnchors))
		if maxEntropy > 0 {
			analysis.DiversityScore = entropy / maxEntropy
		}
	}

	// Get top anchors
	anchors := make([]AnchorCount, 0, len(anchorCounts))
	for text, count := range anchorCounts {
		anchors = append(anchors, AnchorCount{Text: text, Count: count})
	}
	sort.Slice(anchors, func(i, j int) bool {
		return anchors[i].Count > anchors[j].Count
	})

	if len(anchors) > 10 {
		analysis.TopAnchors = anchors[:10]
	} else {
		analysis.TopAnchors = anchors
	}

	return analysis
}

// AnalyzeLinkEquity generates link equity and anchor text findings
func AnalyzeLinkEquity(prResults []PageRankResult, links []LinkResult, pages []PageResult) []RawFinding {
	var findings []RawFinding

	if len(prResults) == 0 {
		return findings
	}

	// Find pages with very low PageRank despite being important
	lowPRPages := []string{}
	for _, pr := range prResults {
		// Pages with less than 10% of max PageRank
		if pr.PageRank < 10 && pr.InLinks > 0 {
			lowPRPages = append(lowPRPages, pr.URL)
		}
	}

	if len(lowPRPages) > 0 && len(lowPRPages) < len(pages)/2 {
		findings = append(findings, RawFinding{
			Category:      "link_equity",
			Code:          "low_page_authority",
			Severity:      "medium",
			Title:         "Pages with low internal link authority",
			Description:   "These pages receive significantly less link equity than others. Consider improving internal linking.",
			Evidence:      map[string]interface{}{"metric": "PageRank < 10%"},
			AffectedCount: len(lowPRPages),
			SampleURLs:    getSampleURLs(lowPRPages, 5),
			ImpactScore:   6,
			EffortScore:   4,
		})
	}

	// Check for pages with no incoming links (true orphans)
	noInlinks := []string{}
	for _, pr := range prResults {
		if pr.InLinks == 0 {
			noInlinks = append(noInlinks, pr.URL)
		}
	}

	// Exclude homepage (usually has no internal inlinks)
	if len(noInlinks) > 1 {
		findings = append(findings, RawFinding{
			Category:      "link_equity",
			Code:          "no_incoming_links",
			Severity:      "high",
			Title:         "Pages with zero incoming internal links",
			Description:   "Orphan pages cannot receive link equity and may not be discovered by search engines.",
			Evidence:      map[string]interface{}{"incoming_links": 0},
			AffectedCount: len(noInlinks),
			SampleURLs:    getSampleURLs(noInlinks, 5),
			ImpactScore:   8,
			EffortScore:   3,
		})
	}

	// Check for link hoarding (pages with many outlinks)
	linkHoarders := []string{}
	for _, pr := range prResults {
		if pr.OutLinks > 100 {
			linkHoarders = append(linkHoarders, pr.URL)
		}
	}

	if len(linkHoarders) > 0 {
		findings = append(findings, RawFinding{
			Category:      "link_equity",
			Code:          "excessive_outlinks",
			Severity:      "low",
			Title:         "Pages with excessive outbound links (> 100)",
			Description:   "Pages with many outbound links dilute PageRank passed to each linked page.",
			Evidence:      map[string]interface{}{"threshold": 100},
			AffectedCount: len(linkHoarders),
			SampleURLs:    getSampleURLs(linkHoarders, 5),
			ImpactScore:   4,
			EffortScore:   5,
		})
	}

	// Analyze anchor text diversity using Shannon entropy
	analyzer := NewLinkEquityAnalyzer()
	lowDiversity := []string{}

	for _, page := range pages {
		if page.StatusCode == 200 {
			analysis := analyzer.AnalyzeAnchorTextDiversity(page.URL, links)
			// Low diversity (< 0.3) with sufficient links (> 5)
			if analysis.TotalLinks >= 5 && analysis.DiversityScore < 0.3 {
				lowDiversity = append(lowDiversity, page.URL)
			}
		}
	}

	if len(lowDiversity) > 0 {
		findings = append(findings, RawFinding{
			Category:      "link_equity",
			Code:          "low_anchor_diversity",
			Severity:      "medium",
			Title:         "Pages with low anchor text diversity",
			Description:   "Repetitive anchor text may appear unnatural to search engines. Vary your anchor text.",
			Evidence:      map[string]interface{}{"diversity_threshold": 0.3, "metric": "Shannon entropy"},
			AffectedCount: len(lowDiversity),
			SampleURLs:    getSampleURLs(lowDiversity, 5),
			ImpactScore:   5,
			EffortScore:   4,
		})
	}

	return findings
}

// AnalyzeNofollowLinks generates nofollow/sponsored/ugc link findings
func AnalyzeNofollowLinks(links []LinkResult) []RawFinding {
	var findings []RawFinding

	nofollowInternal := []string{}
	sponsoredLinks := []string{}
	ugcLinks := []string{}

	for _, link := range links {
		relLower := strings.ToLower(link.Rel)

		if strings.Contains(relLower, "nofollow") {
			// Check if internal nofollow (bad practice)
			nofollowInternal = append(nofollowInternal, link.FromURL)
		}
		if strings.Contains(relLower, "sponsored") {
			sponsoredLinks = append(sponsoredLinks, link.FromURL)
		}
		if strings.Contains(relLower, "ugc") {
			ugcLinks = append(ugcLinks, link.FromURL)
		}
	}

	// Get unique pages
	uniqueNofollow := uniqueStrings(nofollowInternal)

	if len(uniqueNofollow) > 0 {
		findings = append(findings, RawFinding{
			Category:      "link_equity",
			Code:          "internal_nofollow",
			Severity:      "medium",
			Title:         "Internal links with nofollow attribute",
			Description:   "Using nofollow on internal links wastes PageRank. Remove nofollow from internal links unless intentional.",
			Evidence:      map[string]interface{}{"rel": "nofollow"},
			AffectedCount: len(uniqueNofollow),
			SampleURLs:    getSampleURLs(uniqueNofollow, 5),
			ImpactScore:   6,
			EffortScore:   2,
		})
	}

	return findings
}

func uniqueStrings(strs []string) []string {
	seen := make(map[string]bool)
	result := make([]string, 0, len(strs))
	for _, s := range strs {
		if !seen[s] {
			seen[s] = true
			result = append(result, s)
		}
	}
	return result
}
