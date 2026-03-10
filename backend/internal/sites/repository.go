package sites

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/rankpulse/backend/internal/infra/database"
)

type Repository struct {
	db *database.DB
}

func NewRepository(db *database.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Create(ctx context.Context, site *Site, settings *SiteSettings) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// Create site
	err = tx.QueryRowContext(ctx,
		`INSERT INTO sites (id, org_id, name, base_url, business_type, country, status, created_at, updated_at) 
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9) RETURNING id`,
		site.ID, site.OrgID, site.Name, site.BaseURL, site.BusinessType, site.Country,
		site.Status, site.CreatedAt, site.UpdatedAt,
	).Scan(&site.ID)
	if err != nil {
		return fmt.Errorf("failed to create site: %w", err)
	}

	// Create default settings
	_, err = tx.ExecContext(ctx,
		`INSERT INTO site_settings (site_id, crawl_limit, include_subdomains, schedule_frequency, notify_email, created_at, updated_at) 
		 VALUES ($1, $2, $3, $4, $5, $6, $7)`,
		settings.SiteID, settings.CrawlLimit, settings.IncludeSubdomains,
		settings.ScheduleFrequency, settings.NotifyEmail, settings.CreatedAt, settings.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("failed to create site settings: %w", err)
	}

	return tx.Commit()
}

func (r *Repository) GetByID(ctx context.Context, siteID, orgID uuid.UUID) (*Site, error) {
	site := &Site{}
	err := r.db.QueryRowContext(ctx,
		`SELECT id, org_id, name, base_url, business_type, country, status, created_at, updated_at, last_audit_at 
		 FROM sites WHERE id = $1 AND org_id = $2`,
		siteID, orgID,
	).Scan(&site.ID, &site.OrgID, &site.Name, &site.BaseURL, &site.BusinessType, &site.Country,
		&site.Status, &site.CreatedAt, &site.UpdatedAt, &site.LastAuditAt)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return site, nil
}

func (r *Repository) ListByOrg(ctx context.Context, orgID uuid.UUID) ([]*Site, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT id, org_id, name, base_url, business_type, country, status, created_at, updated_at, last_audit_at 
		 FROM sites WHERE org_id = $1 AND status != 'deleted' ORDER BY created_at DESC`,
		orgID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var sites []*Site
	for rows.Next() {
		site := &Site{}
		if err := rows.Scan(&site.ID, &site.OrgID, &site.Name, &site.BaseURL, &site.BusinessType, &site.Country,
			&site.Status, &site.CreatedAt, &site.UpdatedAt, &site.LastAuditAt); err != nil {
			return nil, err
		}
		sites = append(sites, site)
	}
	return sites, rows.Err()
}

func (r *Repository) Update(ctx context.Context, site *Site) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE sites SET name = $1, business_type = $2, country = $3, status = $4, updated_at = $5 
		 WHERE id = $6 AND org_id = $7`,
		site.Name, site.BusinessType, site.Country, site.Status, time.Now(), site.ID, site.OrgID,
	)
	return err
}

func (r *Repository) Delete(ctx context.Context, siteID, orgID uuid.UUID) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE sites SET status = 'deleted', updated_at = $1 WHERE id = $2 AND org_id = $3`,
		time.Now(), siteID, orgID,
	)
	return err
}

func (r *Repository) GetSettings(ctx context.Context, siteID uuid.UUID) (*SiteSettings, error) {
	settings := &SiteSettings{}
	err := r.db.QueryRowContext(ctx,
		`SELECT site_id, crawl_limit, include_subdomains, schedule_frequency, notify_email, created_at, updated_at 
		 FROM site_settings WHERE site_id = $1`,
		siteID,
	).Scan(&settings.SiteID, &settings.CrawlLimit, &settings.IncludeSubdomains,
		&settings.ScheduleFrequency, &settings.NotifyEmail, &settings.CreatedAt, &settings.UpdatedAt)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return settings, nil
}

func (r *Repository) UpdateSettings(ctx context.Context, settings *SiteSettings) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE site_settings SET crawl_limit = $1, include_subdomains = $2, schedule_frequency = $3, 
		 notify_email = $4, updated_at = $5 WHERE site_id = $6`,
		settings.CrawlLimit, settings.IncludeSubdomains, settings.ScheduleFrequency,
		settings.NotifyEmail, time.Now(), settings.SiteID,
	)
	return err
}

func (r *Repository) CountByOrg(ctx context.Context, orgID uuid.UUID) (int, error) {
	var count int
	err := r.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM sites WHERE org_id = $1 AND status != 'deleted'`,
		orgID,
	).Scan(&count)
	return count, err
}
