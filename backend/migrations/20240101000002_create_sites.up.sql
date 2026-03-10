-- Sites
CREATE TABLE sites (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    org_id UUID NOT NULL REFERENCES orgs(id) ON DELETE CASCADE,
    name VARCHAR(255) NOT NULL,
    base_url VARCHAR(500) NOT NULL,
    business_type VARCHAR(100),
    country VARCHAR(2),
    status VARCHAR(20) NOT NULL DEFAULT 'active',
    last_audit_at TIMESTAMP,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_sites_org_id ON sites(org_id);
CREATE INDEX idx_sites_created_at ON sites(created_at);
CREATE INDEX idx_sites_status ON sites(status);

-- Site settings
CREATE TABLE site_settings (
    site_id UUID PRIMARY KEY REFERENCES sites(id) ON DELETE CASCADE,
    crawl_limit INTEGER NOT NULL DEFAULT 500,
    include_subdomains BOOLEAN NOT NULL DEFAULT false,
    schedule_frequency VARCHAR(20) NOT NULL DEFAULT 'monthly',
    notify_email VARCHAR(255) DEFAULT '',
    exclude_patterns TEXT[],
    include_patterns TEXT[],
    next_run_at TIMESTAMP,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW()
);
