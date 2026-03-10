package analyzer

import (
	"context"

	"github.com/google/uuid"
	"github.com/rankpulse/backend/internal/audits"
	"go.uber.org/zap"
)

// Analyzer orchestrates findings generation
type Analyzer struct {
	logger *zap.Logger
}

// NewAnalyzer creates a new analyzer instance
func NewAnalyzer(logger *zap.Logger) *Analyzer {
	return &Analyzer{
		logger: logger,
	}
}

// AnalyzeResults contains all crawl and metrics data
type AnalyzeResults struct {
	Pages             []PageResult
	Links             []LinkResult
	Metrics           []MetricsResult
	StructuredData    []StructuredDataResult
	H1Data            map[string][]string  // URL -> list of H1s
	Images            []ImageResult        // Image data for alt text analysis
	TechnicalData     *TechnicalSEOData    // Sitemap and other technical data
	ContentWordCounts map[string]int       // URL -> word count
	HreflangEntries   []HreflangEntry      // Hreflang entries for i18n analysis
	ExternalLinks     []ExternalLinkResult // External links for auditing
	BaseDomain        string               // Base domain for external link detection

	// Advanced analysis data
	ContentAnalysis []ContentAnalysisResult // TF-IDF, readability
	RobotsTxt       *RobotsTxtResult        // Robots.txt analysis
	ViewportData    []ViewportResult        // Mobile viewport data
	FreshnessData   []FreshnessResult       // Content freshness
	MixedContent    []MixedContentResult    // HTTPS mixed content
}

// PageResult represents a single crawled page
type PageResult struct {
	URL             string
	URLHash         string
	StatusCode      int
	Title           string
	MetaDescription string
	H1              string
	CanonicalURL    string
	RobotsMeta      string
	XRobotsTag      string
	HTMLHash        string
	TemplateCluster string
	Depth           int
}

// LinkResult represents a link between pages
type LinkResult struct {
	FromURL    string
	ToURL      string
	AnchorText string
	Rel        string
}

// MetricsResult represents performance metrics
type MetricsResult struct {
	URL             string
	LCP             int
	CLS             float64
	INP             int
	TTFB            int
	LighthouseScore int
}

// StructuredDataResult represents structured data validation
type StructuredDataResult struct {
	URL    string
	Types  []string
	Valid  bool
	Errors []string
}

// Analyze generates findings from crawl results
func (a *Analyzer) Analyze(ctx context.Context, runID, siteID, orgID uuid.UUID, results *AnalyzeResults) ([]*audits.Finding, []*audits.Recommendation, error) {
	var findings []*audits.Finding
	var recommendations []*audits.Recommendation

	a.logger.Info("starting analysis", zap.String("run_id", runID.String()), zap.Int("pages", len(results.Pages)))

	// Analyze crawlability and indexability
	crawlFindings := AnalyzeCrawlability(results.Pages)
	findings = append(findings, a.convertFindings(runID, siteID, orgID, crawlFindings)...)

	// Analyze canonicalization
	canonFindings := AnalyzeCanonical(results.Pages)
	findings = append(findings, a.convertFindings(runID, siteID, orgID, canonFindings)...)

	// Analyze performance
	perfFindings := AnalyzePerformance(results.Metrics, results.Pages)
	findings = append(findings, a.convertFindings(runID, siteID, orgID, perfFindings)...)

	// Analyze structured data
	sdFindings := AnalyzeStructuredData(results.StructuredData)
	findings = append(findings, a.convertFindings(runID, siteID, orgID, sdFindings)...)

	// Analyze internal linking
	linkFindings := AnalyzeInternalLinking(results.Pages, results.Links)
	findings = append(findings, a.convertFindings(runID, siteID, orgID, linkFindings)...)

	// Analyze on-page SEO (title, meta description)
	onPageFindings := AnalyzeOnPage(results.Pages)
	findings = append(findings, a.convertFindings(runID, siteID, orgID, onPageFindings)...)

	// Analyze H1 tags (if H1 data available)
	if results.H1Data != nil {
		h1Findings := AnalyzeH1Tags(results.Pages, results.H1Data)
		findings = append(findings, a.convertFindings(runID, siteID, orgID, h1Findings)...)
	}

	// Analyze images (if image data available)
	if results.Images != nil {
		imageFindings := AnalyzeImages(results.Images)
		findings = append(findings, a.convertFindings(runID, siteID, orgID, imageFindings)...)
	}

	// Analyze technical SEO
	techFindings := AnalyzeTechnicalSEO(results.Pages, results.TechnicalData)
	findings = append(findings, a.convertFindings(runID, siteID, orgID, techFindings)...)

	// Analyze content (thin content)
	if results.ContentWordCounts != nil {
		contentFindings := AnalyzeContent(results.Pages, results.ContentWordCounts)
		findings = append(findings, a.convertFindings(runID, siteID, orgID, contentFindings)...)
	}

	// Analyze hreflang (if i18n data available)
	if results.HreflangEntries != nil {
		hreflangFindings := AnalyzeHreflang(results.HreflangEntries, results.Pages)
		findings = append(findings, a.convertFindings(runID, siteID, orgID, hreflangFindings)...)
	}

	// Analyze external links
	if results.ExternalLinks != nil && results.BaseDomain != "" {
		extLinkFindings := AnalyzeExternalLinks(results.ExternalLinks, results.BaseDomain)
		findings = append(findings, a.convertFindings(runID, siteID, orgID, extLinkFindings)...)
	}

	// ===== ADVANCED ANALYSIS =====

	// Analyze content quality (readability, keyword stuffing)
	if results.ContentAnalysis != nil {
		qualityFindings := AnalyzeContentQuality(results.ContentAnalysis, results.Pages)
		findings = append(findings, a.convertFindings(runID, siteID, orgID, qualityFindings)...)
	}

	// Analyze robots.txt
	robotsFindings := AnalyzeRobotsTxt(results.RobotsTxt, results.Pages)
	findings = append(findings, a.convertFindings(runID, siteID, orgID, robotsFindings)...)

	// Analyze mobile viewport
	if results.ViewportData != nil {
		viewportFindings := AnalyzeMobileViewport(results.ViewportData)
		findings = append(findings, a.convertFindings(runID, siteID, orgID, viewportFindings)...)
	}

	// Analyze content freshness
	if results.FreshnessData != nil {
		freshnessFindings := AnalyzeContentFreshness(results.FreshnessData, results.Pages)
		findings = append(findings, a.convertFindings(runID, siteID, orgID, freshnessFindings)...)
	}

	// Analyze mixed content
	if results.MixedContent != nil {
		mixedFindings := AnalyzeMixedContent(results.MixedContent)
		findings = append(findings, a.convertFindings(runID, siteID, orgID, mixedFindings)...)
	}

	// Analyze duplicate meta descriptions
	dupMetaFindings := AnalyzeDuplicateMetaDescriptions(results.Pages)
	findings = append(findings, a.convertFindings(runID, siteID, orgID, dupMetaFindings)...)

	// Analyze content gaps
	gapFindings := AnalyzeContentGaps(results.Pages)
	findings = append(findings, a.convertFindings(runID, siteID, orgID, gapFindings)...)

	// Analyze link equity (PageRank)
	linkEquityAnalyzer := NewLinkEquityAnalyzer()
	prResults := linkEquityAnalyzer.CalculatePageRank(results.Pages, results.Links)
	if prResults != nil {
		equityFindings := AnalyzeLinkEquity(prResults, results.Links, results.Pages)
		findings = append(findings, a.convertFindings(runID, siteID, orgID, equityFindings)...)

		// Analyze nofollow links
		nofollowFindings := AnalyzeNofollowLinks(results.Links)
		findings = append(findings, a.convertFindings(runID, siteID, orgID, nofollowFindings)...)
	}

	// Calculate priority scores
	for _, finding := range findings {
		finding.PriorityScore = CalculatePriorityScore(finding.ImpactScore, finding.EffortScore, finding.AffectedCount)
	}

	// Generate recommendations
	recommendations = GenerateRecommendations(runID, findings)

	a.logger.Info("analysis completed",
		zap.Int("findings", len(findings)),
		zap.Int("recommendations", len(recommendations)))

	return findings, recommendations, nil
}

func (a *Analyzer) convertFindings(runID, siteID, orgID uuid.UUID, rawFindings []RawFinding) []*audits.Finding {
	converted := make([]*audits.Finding, len(rawFindings))
	for i, raw := range rawFindings {
		converted[i] = &audits.Finding{
			ID:            uuid.New(),
			RunID:         runID,
			SiteID:        siteID,
			OrgID:         orgID,
			Category:      raw.Category,
			Code:          raw.Code,
			Severity:      raw.Severity,
			Title:         raw.Title,
			Description:   raw.Description,
			Evidence:      raw.Evidence,
			AffectedCount: raw.AffectedCount,
			SampleURLs:    raw.SampleURLs,
			ImpactScore:   raw.ImpactScore,
			EffortScore:   raw.EffortScore,
		}
	}
	return converted
}

// RawFinding is an intermediate finding structure
type RawFinding struct {
	Category      string
	Code          string
	Severity      string
	Title         string
	Description   string
	Evidence      map[string]interface{}
	AffectedCount int
	SampleURLs    []string
	ImpactScore   int
	EffortScore   int
}
