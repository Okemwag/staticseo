package analyzer

import (
	"github.com/google/uuid"
	"github.com/rankpulse/backend/internal/audits"
)

// GenerateRecommendations creates actionable recommendations from findings
func GenerateRecommendations(runID uuid.UUID, findings []*audits.Finding) []*audits.Recommendation {
	var recommendations []*audits.Recommendation

	// Group findings by category
	categoryFindings := make(map[string][]*audits.Finding)
	for _, finding := range findings {
		categoryFindings[finding.Category] = append(categoryFindings[finding.Category], finding)
	}

	// Generate recommendations for each category
	for category, catFindings := range categoryFindings {
		rec := generateCategoryRecommendation(runID, category, catFindings)
		if rec != nil {
			recommendations = append(recommendations, rec)
		}
	}

	return recommendations
}

func generateCategoryRecommendation(runID uuid.UUID, category string, findings []*audits.Finding) *audits.Recommendation {
	relatedIDs := make([]uuid.UUID, len(findings))
	for i, f := range findings {
		relatedIDs[i] = f.ID
	}

	var title, rationale string
	var steps []string
	var priority float64

	switch category {
	case "crawlability":
		title = "Fix crawlability and indexability issues"
		rationale = "Ensure all important pages can be crawled and indexed by search engines"
		steps = []string{
			"Review and remove noindex tags from important pages",
			"Fix or redirect broken URLs (404 errors)",
			"Implement proper redirect chains (avoid multiple hops)",
			"Update internal links to point to correct URLs",
		}
		priority = 90

	case "canonicalization":
		title = "Address canonical tag and duplicate content issues"
		rationale = "Consolidate ranking signals and avoid confusion about preferred page versions"
		steps = []string{
			"Add self-referential canonical tags to all pages",
			"Review canonical tags pointing to different URLs",
			"Consolidate duplicate content or implement proper canonicalization",
			"Use 301 redirects for permanent URL changes",
		}
		priority = 85

	case "performance":
		title = "Improve Core Web Vitals and page performance"
		rationale = "Better performance improves user experience and can positively impact rankings"
		steps = []string{
			"Optimize images (compress, use modern formats like WebP)",
			"Implement lazy loading for below-the-fold images",
			"Minimize JavaScript and CSS (code splitting, defer non-critical)",
			"Use a CDN for faster content delivery",
			"Reserve space for dynamic content to reduce CLS",
		}
		priority = 80

	case "structured_data":
		title = "Implement and fix structured data markup"
		rationale = "Structured data enables rich results and helps search engines understand content"
		steps = []string{
			"Add appropriate schema.org markup to key pages",
			"Fix validation errors in existing structured data",
			"Test markup using Google's Rich Results Test",
			"Monitor Search Console for structured data issues",
		}
		priority = 70

	case "internal_linking":
		title = "Optimize internal linking structure"
		rationale = "Better internal linking improves crawlability and distributes page authority"
		steps = []string{
			"Add links to orphan pages from relevant content",
			"Flatten site structure to reduce click depth",
			"Use descriptive anchor text for internal links",
			"Ensure important pages are linked from high-authority pages",
		}
		priority = 75

	case "on_page":
		title = "Optimize title tags and meta descriptions"
		rationale = "Well-crafted titles and meta descriptions improve click-through rates and rankings"
		steps = []string{
			"Add unique, descriptive title tags to all pages (30-60 characters)",
			"Write compelling meta descriptions (70-160 characters)",
			"Ensure each page has exactly one H1 tag",
			"Fix duplicate titles across the site",
		}
		priority = 85

	case "accessibility":
		title = "Improve image accessibility"
		rationale = "Alt text improves accessibility and helps search engines understand image content"
		steps = []string{
			"Add descriptive alt text to all images",
			"Replace generic alt text (e.g., 'image', 'photo') with specific descriptions",
			"Ensure decorative images have empty alt attributes",
		}
		priority = 65

	case "security":
		title = "Ensure site security with HTTPS"
		rationale = "HTTPS is a ranking signal and essential for user trust"
		steps = []string{
			"Obtain and install SSL certificate",
			"Redirect all HTTP URLs to HTTPS",
			"Update internal links to use HTTPS",
			"Check for mixed content warnings",
		}
		priority = 95

	case "technical":
		title = "Fix technical SEO issues"
		rationale = "Technical SEO ensures search engines can efficiently crawl and index your site"
		steps = []string{
			"Create and submit XML sitemap",
			"Ensure sitemap includes all important pages",
			"Validate sitemap format with online tools",
		}
		priority = 80

	case "content":
		title = "Improve content quality and depth"
		rationale = "Comprehensive content is more likely to rank well and satisfy user intent"
		steps = []string{
			"Expand thin content pages (< 300 words) with valuable information",
			"Consolidate or noindex very thin pages",
			"Add relevant images, videos, or other media",
		}
		priority = 70

	case "international":
		title = "Optimize hreflang implementation"
		rationale = "Proper hreflang helps search engines serve the right language/region version"
		steps = []string{
			"Add self-referencing hreflang tags to all pages",
			"Ensure bidirectional hreflang references",
			"Use valid ISO 639-1 language codes",
			"Add x-default for language selection pages",
		}
		priority = 60

	case "links":
		title = "Audit and fix external links"
		rationale = "Broken external links create poor user experience"
		steps = []string{
			"Fix or remove broken external links",
			"Review nofollow usage on external links",
			"Ensure external links open in new tabs where appropriate",
		}
		priority = 55

	case "content_quality":
		title = "Improve content readability and quality"
		rationale = "Readable content keeps users engaged and improves search rankings"
		steps = []string{
			"Simplify complex sentences for better readability (target Flesch score > 60)",
			"Break up long paragraphs into shorter sections",
			"Use headings and bullet points for scannability",
			"Avoid keyword stuffing (keep density < 3%)",
		}
		priority = 72

	case "link_equity":
		title = "Optimize internal link equity distribution"
		rationale = "Proper internal linking distributes PageRank and improves authority"
		steps = []string{
			"Add internal links to orphan pages from relevant content",
			"Link important pages from high-authority pages",
			"Reduce excessive outbound links on single pages",
			"Diversify anchor text for internal links",
			"Remove nofollow from internal links (unless intentional)",
		}
		priority = 78

	case "mobile":
		title = "Ensure mobile-friendly viewport configuration"
		rationale = "Mobile-friendliness is a ranking factor and most traffic is mobile"
		steps = []string{
			"Add viewport meta tag: width=device-width, initial-scale=1",
			"Avoid fixed-width viewport settings",
			"Allow user scaling for accessibility",
			"Test pages with Google's Mobile-Friendly Test",
		}
		priority = 88

	default:
		return nil
	}

	return &audits.Recommendation{
		RunID:             runID,
		Title:             title,
		Rationale:         rationale,
		Steps:             steps,
		RelatedFindingIDs: relatedIDs,
		PriorityScore:     priority,
	}
}
