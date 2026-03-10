package sites

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"time"

	"github.com/google/uuid"
	"github.com/rankpulse/backend/internal/crawler"
	"github.com/rankpulse/backend/internal/infra/database"
)

type Service struct {
	repo *Repository
}

var ErrSiteLimitReached = errors.New("site limit reached for current plan")

func NewService(db *database.DB) *Service {
	return &Service{
		repo: NewRepository(db),
	}
}

func (s *Service) CreateSite(ctx context.Context, orgID uuid.UUID, req *CreateSiteRequest, plan string) (*Site, error) {
	// Validate and normalize URL
	baseURL, err := normalizeURL(req.BaseURL)
	if err != nil {
		return nil, fmt.Errorf("invalid base URL: %w", err)
	}
	if err := crawler.ValidateURL(baseURL); err != nil {
		return nil, fmt.Errorf("invalid base URL: %w", err)
	}

	// Determine crawl limit based on plan
	crawlLimit := getCrawlLimitForPlan(plan)
	siteLimit := getSiteLimitForPlan(plan)

	count, err := s.repo.CountByOrg(ctx, orgID)
	if err != nil {
		return nil, fmt.Errorf("failed to count sites: %w", err)
	}
	if count >= siteLimit {
		return nil, ErrSiteLimitReached
	}

	now := time.Now()
	site := &Site{
		ID:           uuid.New(),
		OrgID:        orgID,
		Name:         req.Name,
		BaseURL:      baseURL,
		BusinessType: req.BusinessType,
		Country:      req.Country,
		Status:       "active",
		CreatedAt:    now,
		UpdatedAt:    now,
	}

	settings := &SiteSettings{
		SiteID:            site.ID,
		CrawlLimit:        crawlLimit,
		IncludeSubdomains: false,
		ScheduleFrequency: getScheduleForPlan(plan),
		NotifyEmail:       "",
		CreatedAt:         now,
		UpdatedAt:         now,
	}

	if err := s.repo.Create(ctx, site, settings); err != nil {
		return nil, err
	}

	return site, nil
}

func (s *Service) GetSite(ctx context.Context, siteID, orgID uuid.UUID) (*Site, error) {
	return s.repo.GetByID(ctx, siteID, orgID)
}

func (s *Service) ListSites(ctx context.Context, orgID uuid.UUID) ([]*Site, error) {
	return s.repo.ListByOrg(ctx, orgID)
}

func (s *Service) UpdateSite(ctx context.Context, siteID, orgID uuid.UUID, req *UpdateSiteRequest) (*Site, error) {
	site, err := s.repo.GetByID(ctx, siteID, orgID)
	if err != nil {
		return nil, err
	}
	if site == nil {
		return nil, fmt.Errorf("site not found")
	}

	if req.Name != nil {
		site.Name = *req.Name
	}
	if req.BusinessType != nil {
		site.BusinessType = *req.BusinessType
	}
	if req.Country != nil {
		site.Country = *req.Country
	}
	if req.Status != nil {
		site.Status = *req.Status
	}

	if err := s.repo.Update(ctx, site); err != nil {
		return nil, err
	}

	return site, nil
}

func (s *Service) DeleteSite(ctx context.Context, siteID, orgID uuid.UUID) error {
	return s.repo.Delete(ctx, siteID, orgID)
}

func (s *Service) GetSettings(ctx context.Context, siteID, orgID uuid.UUID) (*SiteSettings, error) {
	// Verify site belongs to org
	site, err := s.repo.GetByID(ctx, siteID, orgID)
	if err != nil {
		return nil, err
	}
	if site == nil {
		return nil, fmt.Errorf("site not found")
	}

	return s.repo.GetSettings(ctx, siteID)
}

func (s *Service) UpdateSettings(ctx context.Context, siteID, orgID uuid.UUID, req *UpdateSettingsRequest) (*SiteSettings, error) {
	// Verify site belongs to org
	site, err := s.repo.GetByID(ctx, siteID, orgID)
	if err != nil {
		return nil, err
	}
	if site == nil {
		return nil, fmt.Errorf("site not found")
	}

	settings, err := s.repo.GetSettings(ctx, siteID)
	if err != nil {
		return nil, err
	}

	if req.CrawlLimit != nil {
		settings.CrawlLimit = *req.CrawlLimit
	}
	if req.IncludeSubdomains != nil {
		settings.IncludeSubdomains = *req.IncludeSubdomains
	}
	if req.ScheduleFrequency != nil {
		settings.ScheduleFrequency = *req.ScheduleFrequency
	}
	if req.NotifyEmail != nil {
		settings.NotifyEmail = *req.NotifyEmail
	}

	if err := s.repo.UpdateSettings(ctx, settings); err != nil {
		return nil, err
	}

	return settings, nil
}

func (s *Service) CountSites(ctx context.Context, orgID uuid.UUID) (int, error) {
	return s.repo.CountByOrg(ctx, orgID)
}

// Helper functions

func normalizeURL(rawURL string) (string, error) {
	u, err := url.Parse(rawURL)
	if err != nil {
		return "", err
	}

	// Ensure scheme
	if u.Scheme == "" {
		u.Scheme = "https"
	}

	// Normalize scheme to https preference
	if u.Scheme != "http" && u.Scheme != "https" {
		return "", fmt.Errorf("invalid URL scheme: %s", u.Scheme)
	}

	// Remove trailing slash
	u.Path = ""
	u.RawQuery = ""
	u.Fragment = ""

	return u.String(), nil
}

func getCrawlLimitForPlan(plan string) int {
	switch plan {
	case "one_time", "starter":
		return 500
	case "growth":
		return 5000
	case "pro":
		return 25000
	default:
		return 500
	}
}

func getScheduleForPlan(plan string) string {
	switch plan {
	case "pro":
		return "weekly"
	case "growth", "starter":
		return "monthly"
	default:
		return "monthly"
	}
}

func getSiteLimitForPlan(plan string) int {
	switch plan {
	case "growth":
		return 5
	case "pro":
		return 20
	case "one_time", "starter":
		return 1
	default:
		return 1
	}
}
