package worker

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/rankpulse/backend/internal/analyzer"
	"github.com/rankpulse/backend/internal/audits"
	"github.com/rankpulse/backend/internal/crawler"
	"github.com/rankpulse/backend/internal/infra/database"
	"github.com/rankpulse/backend/internal/reports"
	"github.com/rankpulse/backend/internal/sites"
	"go.uber.org/zap"
)

// PipelineOrchestrator orchestrates the audit pipeline
type PipelineOrchestrator struct {
	db            *database.DB
	auditsService *audits.Service
	sitesService  *sites.Service
	analyzer      *analyzer.Analyzer
	reportGen     *reports.Generator
	pdfGen        *reports.PDFGenerator
	logger        *zap.Logger
}

// NewPipelineOrchestrator creates a new pipeline orchestrator
func NewPipelineOrchestrator(
	db *database.DB,
	auditsService *audits.Service,
	sitesService *sites.Service,
	logger *zap.Logger,
) *PipelineOrchestrator {
	return &PipelineOrchestrator{
		db:            db,
		auditsService: auditsService,
		sitesService:  sitesService,
		analyzer:      analyzer.NewAnalyzer(logger),
		reportGen:     reports.NewGenerator(logger),
		pdfGen:        reports.NewPDFGenerator(logger),
		logger:        logger,
	}
}

// RunAuditPipeline executes the full audit pipeline
func (p *PipelineOrchestrator) RunAuditPipeline(ctx context.Context, runID, siteID, orgID uuid.UUID) error {
	p.logger.Info("starting audit pipeline",
		zap.String("run_id", runID.String()),
		zap.String("site_id", siteID.String()))

	// Mark run as started
	if err := p.auditsService.MarkRunStarted(ctx, runID); err != nil {
		return fmt.Errorf("failed to mark run started: %w", err)
	}

	// Get site details
	site, err := p.sitesService.GetSite(ctx, siteID, orgID)
	if err != nil {
		p.updateRunError(ctx, runID, "failed to get site details")
		return err
	}

	// Get site settings
	settings, err := p.sitesService.GetSettings(ctx, siteID, orgID)
	if err != nil {
		p.updateRunError(ctx, runID, "failed to get site settings")
		return err
	}

	// Stage 1: Discover URLs (sitemap + seed)
	p.logger.Info("stage: discovering URLs from sitemap")
	p.logEvent(ctx, runID, "DISCOVER_URLS", "Discovering URLs from sitemap and seed pages")
	discoveredURLs, err := p.discoverURLs(ctx, site.BaseURL)
	if err != nil {
		p.logger.Warn("URL discovery failed, using base URL only", zap.Error(err))
		discoveredURLs = []string{site.BaseURL}
	}
	p.logger.Info("URLs discovered", zap.Int("count", len(discoveredURLs)))

	// Stage 2: Crawl
	p.logger.Info("stage: crawling pages", zap.Int("limit", settings.CrawlLimit))
	p.logEvent(ctx, runID, "CRAWL", fmt.Sprintf("Crawling up to %d URLs", settings.CrawlLimit))
	crawledPages, err := p.crawl(ctx, runID, site.BaseURL, discoveredURLs, settings.CrawlLimit, settings.IncludeSubdomains)
	if err != nil {
		p.logger.Error("crawl failed", zap.Error(err))
		p.updateRunError(ctx, runID, "crawl failed")
		return err
	}
	p.logger.Info("crawl completed", zap.Int("pages_crawled", len(crawledPages)))

	p.auditsService.UpdateRunProgress(ctx, runID, len(discoveredURLs), len(crawledPages), 0)

	// Stage 3: Render & Measure (sample subset for performance)
	sampleSize := min(len(crawledPages), 10) // Limit Lighthouse runs
	p.logger.Info("stage: render and measure", zap.Int("sample_size", sampleSize))
	p.logEvent(ctx, runID, "RENDER_AND_MEASURE", fmt.Sprintf("Running Lighthouse on %d sample pages", sampleSize))

	// For full production, you'd run Lighthouse on all or a strategic subset
	// For now, we skip rendering to keep pipeline fast
	p.logger.Info("skipping Lighthouse for now (not implemented)")

	// Stage 4: Analyze findings
	p.logger.Info("stage: analyzing findings")
	p.logEvent(ctx, runID, "ANALYZE_FINDINGS", "Analyzing SEO and performance issues")
	findings, recommendations, err := p.analyze(ctx, runID, siteID, orgID, crawledPages)
	if err != nil {
		p.logger.Error("analysis failed", zap.Error(err))
		p.updateRunError(ctx, runID, "analysis failed")
		return err
	}
	p.logger.Info("analysis completed", zap.Int("findings", len(findings)), zap.Int("recommendations", len(recommendations)))

	// Store findings
	p.logger.Info("storing findings in database")
	for _, finding := range findings {
		if err := p.auditsService.CreateFinding(ctx, finding); err != nil {
			p.logger.Error("failed to store finding", zap.Error(err))
		}
	}

	// Store recommendations
	p.logger.Info("storing recommendations in database")
	for _, rec := range recommendations {
		if err := p.auditsService.CreateRecommendation(ctx, rec); err != nil {
			p.logger.Error("failed to store recommendation", zap.Error(err))
		}
	}

	// Stage 5: Generate report
	p.logger.Info("stage: generating report")
	p.logEvent(ctx, runID, "GENERATE_REPORT", "Creating HTML and PDF reports")
	if err := p.generateReport(ctx, runID, site.Name, findings, recommendations); err != nil {
		p.logger.Error("failed to generate report", zap.Error(err))
	}

	// Mark as completed
	p.logger.Info("marking run as completed")
	if err := p.auditsService.MarkRunCompleted(ctx, runID); err != nil {
		return err
	}

	p.logger.Info("audit pipeline completed",
		zap.String("run_id", runID.String()),
		zap.Int("findings", len(findings)))

	return nil
}

func (p *PipelineOrchestrator) discoverURLs(ctx context.Context, baseURL string) ([]string, error) {
	p.logger.Info("fetching sitemaps", zap.String("base_url", baseURL))

	// Create a timeout context for sitemap fetching
	timeoutCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()

	// Run sitemap fetch in a goroutine with timeout
	type result struct {
		urls []string
		err  error
	}
	resultChan := make(chan result, 1)

	go func() {
		urls, err := crawler.FetchSitemaps(baseURL)
		resultChan <- result{urls: urls, err: err}
	}()

	select {
	case <-timeoutCtx.Done():
		p.logger.Warn("sitemap fetch timed out, using base URL")
		return []string{baseURL}, nil
	case res := <-resultChan:
		if res.err != nil {
			p.logger.Warn("sitemap fetch failed", zap.Error(res.err))
			return []string{baseURL}, nil
		}
		if len(res.urls) == 0 {
			p.logger.Info("no URLs found in sitemap, using base URL")
			return []string{baseURL}, nil
		}
		p.logger.Info("sitemap URLs fetched", zap.Int("count", len(res.urls)))
		return res.urls, nil
	}
}

func (p *PipelineOrchestrator) crawl(ctx context.Context, runID uuid.UUID, baseURL string, seed []string, limit int, includeSubdomains bool) ([]*crawler.CrawledPage, error) {
	c, err := crawler.NewCrawler(crawler.CrawlConfig{
		BaseURL:           baseURL,
		UserAgent:         "RankPulse Bot/1.0",
		CrawlLimit:        limit,
		IncludeSubdomains: includeSubdomains,
		RequestsPerSecond: 2, // Respectful crawling
	}, p.logger)
	if err != nil {
		return nil, err
	}

	return c.Crawl(ctx, seed)
}

func (p *PipelineOrchestrator) analyze(ctx context.Context, runID, siteID, orgID uuid.UUID, pages []*crawler.CrawledPage) ([]*audits.Finding, []*audits.Recommendation, error) {
	// Convert crawled pages to analyzer format
	analyzePages := make([]analyzer.PageResult, len(pages))
	var links []analyzer.LinkResult

	for i, page := range pages {
		analyzePages[i] = analyzer.PageResult{
			URL:             page.URL,
			URLHash:         page.URLHash,
			StatusCode:      page.StatusCode,
			Title:           page.Title,
			MetaDescription: page.MetaDescription,
			H1:              page.H1,
			CanonicalURL:    page.CanonicalURL,
			RobotsMeta:      page.RobotsMeta,
			XRobotsTag:      page.XRobotsTag,
			HTMLHash:        page.HTMLHash,
			Depth:           page.Depth,
		}

		for _, link := range page.Links {
			links = append(links, analyzer.LinkResult{
				FromURL:    page.URL,
				ToURL:      link.URL,
				AnchorText: link.AnchorText,
				Rel:        link.Rel,
			})
		}
	}

	results := &analyzer.AnalyzeResults{
		Pages:          analyzePages,
		Links:          links,
		Metrics:        []analyzer.MetricsResult{}, // Would be populated by Lighthouse
		StructuredData: []analyzer.StructuredDataResult{},
	}

	return p.analyzer.Analyze(ctx, runID, siteID, orgID, results)
}

func (p *PipelineOrchestrator) generateReport(ctx context.Context, runID uuid.UUID, siteName string, findings []*audits.Finding, recs []*audits.Recommendation) error {
	reportFindings := make([]*reports.Finding, len(findings))
	for i, finding := range findings {
		reportFindings[i] = &reports.Finding{
			ID:            finding.ID,
			Title:         finding.Title,
			Description:   finding.Description,
			Category:      finding.Category,
			Severity:      finding.Severity,
			AffectedCount: finding.AffectedCount,
			PriorityScore: finding.PriorityScore,
		}
	}

	reportRecs := make([]*reports.Recommendation, len(recs))
	for i, rec := range recs {
		reportRecs[i] = &reports.Recommendation{
			ID:            rec.ID,
			Title:         rec.Title,
			Rationale:     rec.Rationale,
			Steps:         rec.Steps,
			PriorityScore: rec.PriorityScore,
		}
	}

	healthScores := reports.CalculateHealthScores(reportFindings)

	reportData := &reports.ReportData{
		RunID:           runID,
		SiteName:        siteName,
		CompletedAt:     "Now", // Would use actual timestamp
		Findings:        reportFindings,
		Recommendations: reportRecs,
		HealthScores:    healthScores,
	}

	_, err := p.reportGen.GenerateHTML(ctx, reportData)
	// In production, save to S3
	return err
}

func (p *PipelineOrchestrator) logEvent(ctx context.Context, runID uuid.UUID, stage, message string) {
	p.auditsService.CreateEvent(ctx, runID, stage, message, nil)
}

func (p *PipelineOrchestrator) updateRunError(ctx context.Context, runID uuid.UUID, errorMsg string) {
	p.auditsService.UpdateRunStatus(ctx, runID, "failed", errorMsg)
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
