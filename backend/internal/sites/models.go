package sites

import (
	"time"

	"github.com/google/uuid"
)

type Site struct {
	ID           uuid.UUID  `json:"id"`
	OrgID        uuid.UUID  `json:"org_id"`
	Name         string     `json:"name"`
	BaseURL      string     `json:"base_url"`
	BusinessType string     `json:"business_type"` // ecommerce, saas, blog, etc
	Country      string     `json:"country"`       // target country (US, UK, etc)
	Status       string     `json:"status"`        // active, paused, deleted
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
	LastAuditAt  *time.Time `json:"last_audit_at"`
}

type SiteSettings struct {
	SiteID            uuid.UUID `json:"site_id"`
	CrawlLimit        int       `json:"crawl_limit"`
	IncludeSubdomains bool      `json:"include_subdomains"`
	ScheduleFrequency string    `json:"schedule_frequency"` // monthly, weekly
	NotifyEmail       string    `json:"notify_email"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`
}

type CreateSiteRequest struct {
	Name         string `json:"name" validate:"required"`
	BaseURL      string `json:"base_url" validate:"required,url"`
	BusinessType string `json:"business_type" validate:"required"`
	Country      string `json:"country" validate:"required,len=2"` // ISO country code
}

type UpdateSiteRequest struct {
	Name         *string `json:"name,omitempty" validate:"omitempty"`
	Status       *string `json:"status,omitempty" validate:"omitempty,oneof=active paused"`
	BusinessType *string `json:"business_type,omitempty" validate:"omitempty"`
	Country      *string `json:"country,omitempty" validate:"omitempty,len=2"`
}

type UpdateSettingsRequest struct {
	CrawlLimit        *int    `json:"crawl_limit,omitempty" validate:"omitempty,min=10,max=100000"`
	IncludeSubdomains *bool   `json:"include_subdomains,omitempty"`
	ScheduleFrequency *string `json:"schedule_frequency,omitempty" validate:"omitempty,oneof=monthly weekly"`
	NotifyEmail       *string `json:"notify_email,omitempty" validate:"omitempty,email"`
}
