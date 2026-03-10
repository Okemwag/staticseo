package audits

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"github.com/rankpulse/backend/internal/auth"
	"github.com/rankpulse/backend/internal/jobs"
	"github.com/rankpulse/backend/internal/reports"
	"github.com/rankpulse/backend/internal/sites"
	"go.uber.org/zap"
)

type Handler struct {
	service      *Service
	plans        PlanProvider
	sitesService *sites.Service
	queue        *jobs.Queue
	logger       *zap.Logger
	validate     *validator.Validate
	reportGen    *reports.Generator
	pdfGen       *reports.PDFGenerator
}

type PlanProvider interface {
	GetEffectivePlan(ctx context.Context, orgID uuid.UUID) (string, error)
}

func NewHandler(service *Service, sitesService *sites.Service, plans PlanProvider, queue *jobs.Queue, logger *zap.Logger) *Handler {
	return &Handler{
		service:      service,
		plans:        plans,
		sitesService: sitesService,
		queue:        queue,
		logger:       logger,
		validate:     validator.New(),
		reportGen:    reports.NewGenerator(logger),
		pdfGen:       reports.NewPDFGenerator(logger),
	}
}

func (h *Handler) CreateRun(c echo.Context) error {
	claims := c.Get("claims").(*auth.Claims)
	siteID, err := uuid.Parse(c.Param("siteId"))
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid site ID")
	}

	var req CreateRunRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	if err := h.validate.Struct(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}

	plan, err := h.plans.GetEffectivePlan(c.Request().Context(), claims.OrgID)
	if err != nil {
		h.logger.Error("failed to resolve plan", zap.Error(err), zap.String("org_id", claims.OrgID.String()))
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to resolve plan")
	}

	run, err := h.service.CreateRun(c.Request().Context(), siteID, claims.OrgID, req.RunType, plan)
	if err != nil {
		h.logger.Error("failed to create run", zap.Error(err))
		if errors.Is(err, ErrSiteNotFound) {
			return echo.NewHTTPError(http.StatusNotFound, "site not found")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to create audit run")
	}

	// Enqueue job to worker
	if err := h.queue.EnqueueAuditRun(c.Request().Context(), run.ID.String(), siteID.String(), claims.OrgID.String()); err != nil {
		h.logger.Error("failed to enqueue audit job", zap.Error(err), zap.String("run_id", run.ID.String()))
		// Don't fail the request, the run was created successfully
	}

	h.logger.Info("audit run created and enqueued", zap.String("run_id", run.ID.String()), zap.String("site_id", siteID.String()))
	return c.JSON(http.StatusCreated, run)
}

func (h *Handler) ListRunsBySite(c echo.Context) error {
	claims := c.Get("claims").(*auth.Claims)
	siteID, err := uuid.Parse(c.Param("siteId"))
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid site ID")
	}

	limit := 20
	if l := c.QueryParam("limit"); l != "" {
		if parsed, err := strconv.Atoi(l); err == nil {
			limit = parsed
		}
	}

	runs, err := h.service.ListRunsBySite(c.Request().Context(), siteID, claims.OrgID, limit)
	if err != nil {
		h.logger.Error("failed to list runs", zap.Error(err))
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to list audit runs")
	}

	return c.JSON(http.StatusOK, RunListResponse{
		Runs:  runs,
		Total: len(runs),
	})
}

func (h *Handler) GetRun(c echo.Context) error {
	claims := c.Get("claims").(*auth.Claims)
	runID, err := uuid.Parse(c.Param("runId"))
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid run ID")
	}

	run, err := h.service.GetRun(c.Request().Context(), runID, claims.OrgID)
	if err != nil {
		h.logger.Error("failed to get run", zap.Error(err))
		if errors.Is(err, ErrRunNotFound) {
			return echo.NewHTTPError(http.StatusNotFound, "run not found")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to get audit run")
	}

	return c.JSON(http.StatusOK, run)
}

func (h *Handler) GetRunEvents(c echo.Context) error {
	claims := c.Get("claims").(*auth.Claims)
	runID, err := uuid.Parse(c.Param("runId"))
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid run ID")
	}

	events, err := h.service.GetRunEvents(c.Request().Context(), runID, claims.OrgID)
	if err != nil {
		h.logger.Error("failed to get events", zap.Error(err))
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to get audit events")
	}

	return c.JSON(http.StatusOK, EventsListResponse{
		Events: events,
		Total:  len(events),
	})
}

func (h *Handler) GetRunFindings(c echo.Context) error {
	claims := c.Get("claims").(*auth.Claims)
	runID, err := uuid.Parse(c.Param("runId"))
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid run ID")
	}

	findings, err := h.service.GetRunFindings(c.Request().Context(), runID, claims.OrgID)
	if err != nil {
		h.logger.Error("failed to get findings", zap.Error(err))
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to get findings")
	}

	return c.JSON(http.StatusOK, FindingsListResponse{
		Findings: findings,
		Total:    len(findings),
	})
}

func (h *Handler) GetRunReport(c echo.Context) error {
	claims := c.Get("claims").(*auth.Claims)
	runID, err := uuid.Parse(c.Param("runId"))
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid run ID")
	}

	// Verify run exists and belongs to org
	run, err := h.service.GetRun(c.Request().Context(), runID, claims.OrgID)
	if err != nil {
		h.logger.Error("failed to get run", zap.Error(err))
		if errors.Is(err, ErrRunNotFound) {
			return echo.NewHTTPError(http.StatusNotFound, "run not found")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to get run")
	}

	// Get findings and recommendations
	findings, err := h.service.GetRunFindings(c.Request().Context(), runID, claims.OrgID)
	if err != nil {
		h.logger.Error("failed to get findings", zap.Error(err))
		findings = []*Finding{} // Continue with empty findings
	}

	siteName := "Site"
	site, err := h.sitesService.GetSite(c.Request().Context(), run.SiteID, claims.OrgID)
	if err != nil {
		h.logger.Warn("failed to get site for report", zap.Error(err), zap.String("site_id", run.SiteID.String()))
	} else if site != nil && site.Name != "" {
		siteName = site.Name
	}

	// Check if PDF is requested
	format := c.QueryParam("format")

	if format == "pdf" {
		// Generate PDF report
		return h.generatePDFReport(c, run, siteName, findings)
	}

	// Return HTML report by default
	return h.generateHTMLReport(c, run, siteName, findings)
}

func (h *Handler) generateHTMLReport(c echo.Context, run *AuditRun, siteName string, findings []*Finding) error {
	// Get recommendations
	recommendations, err := h.service.GetRecommendations(c.Request().Context(), run.ID, run.OrgID)
	if err != nil {
		h.logger.Warn("failed to get recommendations", zap.Error(err))
		recommendations = []*Recommendation{}
	}

	// Convert findings to report format
	reportFindings := make([]*reports.Finding, len(findings))
	for i, f := range findings {
		reportFindings[i] = &reports.Finding{
			ID:            f.ID,
			Title:         f.Title,
			Description:   f.Description,
			Category:      f.Category,
			Severity:      f.Severity,
			AffectedCount: f.AffectedCount,
			PriorityScore: f.PriorityScore,
		}
	}

	// Convert recommendations to report format
	reportRecs := make([]*reports.Recommendation, len(recommendations))
	for i, r := range recommendations {
		reportRecs[i] = &reports.Recommendation{
			ID:            r.ID,
			Title:         r.Title,
			Rationale:     r.Rationale,
			Steps:         r.Steps,
			PriorityScore: r.PriorityScore,
		}
	}

	// Calculate health scores
	healthScores := reports.CalculateHealthScores(reportFindings)

	// Calculate overall score
	overallScore := (healthScores.Crawlability + healthScores.Performance + healthScores.StructuredData) / 3

	// Count critical issues
	criticalCount := 0
	for _, f := range findings {
		if f.Severity == "critical" {
			criticalCount++
		}
	}

	// Prepare report data
	reportData := &reports.ReportData{
		RunID:           run.ID,
		SiteName:        siteName,
		CompletedAt:     time.Now().Format("January 2, 2006"),
		Findings:        reportFindings,
		Recommendations: reportRecs,
		HealthScores:    healthScores,
		URLsDiscovered:  run.URLsDiscovered,
		PagesCrawled:    run.URLsCrawled,
		CriticalIssues:  criticalCount,
		TotalFindings:   len(findings),
		OverallScore:    overallScore,
	}

	// Generate HTML
	htmlContent, err := h.reportGen.GenerateHTML(c.Request().Context(), reportData)
	if err != nil {
		h.logger.Error("failed to generate HTML report", zap.Error(err))
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to generate report")
	}

	return c.HTMLBlob(http.StatusOK, htmlContent)
}

func (h *Handler) generatePDFReport(c echo.Context, run *AuditRun, siteName string, findings []*Finding) error {
	// Get recommendations
	recommendations, err := h.service.GetRecommendations(c.Request().Context(), run.ID, run.OrgID)
	if err != nil {
		h.logger.Warn("failed to get recommendations", zap.Error(err))
		recommendations = []*Recommendation{}
	}

	// Convert findings to report format
	reportFindings := make([]*reports.Finding, len(findings))
	for i, f := range findings {
		reportFindings[i] = &reports.Finding{
			ID:            f.ID,
			Title:         f.Title,
			Description:   f.Description,
			Category:      f.Category,
			Severity:      f.Severity,
			AffectedCount: f.AffectedCount,
			PriorityScore: f.PriorityScore,
		}
	}

	// Convert recommendations to report format
	reportRecs := make([]*reports.Recommendation, len(recommendations))
	for i, r := range recommendations {
		reportRecs[i] = &reports.Recommendation{
			ID:            r.ID,
			Title:         r.Title,
			Rationale:     r.Rationale,
			Steps:         r.Steps,
			PriorityScore: r.PriorityScore,
		}
	}

	// Calculate health scores
	healthScores := reports.CalculateHealthScores(reportFindings)

	// Calculate overall score
	overallScore := (healthScores.Crawlability + healthScores.Performance + healthScores.StructuredData) / 3

	// Count critical issues
	criticalCount := 0
	for _, f := range findings {
		if f.Severity == "critical" {
			criticalCount++
		}
	}

	// Prepare report data
	reportData := &reports.ReportData{
		RunID:           run.ID,
		SiteName:        siteName,
		CompletedAt:     time.Now().Format("January 2, 2006"),
		Findings:        reportFindings,
		Recommendations: reportRecs,
		HealthScores:    healthScores,
		URLsDiscovered:  run.URLsDiscovered,
		PagesCrawled:    run.URLsCrawled,
		CriticalIssues:  criticalCount,
		TotalFindings:   len(findings),
		OverallScore:    overallScore,
	}

	// Generate HTML
	htmlContent, err := h.reportGen.GenerateHTML(c.Request().Context(), reportData)
	if err != nil {
		h.logger.Error("failed to generate HTML for PDF", zap.Error(err))
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to generate report")
	}

	pdfContent, err := h.pdfGen.GeneratePDF(c.Request().Context(), htmlContent)
	if err != nil {
		h.logger.Error("failed to generate PDF", zap.Error(err))
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to generate PDF report")
	}

	c.Response().Header().Set("Content-Type", "application/pdf")
	c.Response().Header().Set("Content-Disposition", "inline; filename=seo-report.pdf")
	return c.Blob(http.StatusOK, "application/pdf", pdfContent)
}
