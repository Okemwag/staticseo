-- Audit runs
CREATE TABLE audit_runs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    site_id UUID NOT NULL REFERENCES sites(id) ON DELETE CASCADE,
    org_id UUID NOT NULL REFERENCES orgs(id) ON DELETE CASCADE,
    status VARCHAR(50) NOT NULL DEFAULT 'pending', -- pending, running, completed, failed, partial_failed
    run_type VARCHAR(20) NOT NULL, -- one_time, monthly, weekly
    plan_snapshot VARCHAR(20) NOT NULL, -- starter, growth, pro, one_time
    started_at TIMESTAMP,
    finished_at TIMESTAMP,
    error_summary TEXT,
    urls_discovered INTEGER DEFAULT 0,
    urls_crawled INTEGER DEFAULT 0,
    urls_rendered INTEGER DEFAULT 0,
    findings_count INTEGER DEFAULT 0,
    critical_count INTEGER DEFAULT 0,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_audit_runs_site_id ON audit_runs(site_id);
CREATE INDEX idx_audit_runs_org_id ON audit_runs(org_id);
CREATE INDEX idx_audit_runs_status ON audit_runs(status);
CREATE INDEX idx_audit_runs_created_at ON audit_runs(created_at);

-- Audit run events (for progress UI)
CREATE TABLE audit_run_events (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    run_id UUID NOT NULL REFERENCES audit_runs(id) ON DELETE CASCADE,
    stage VARCHAR(50) NOT NULL, -- discover_urls, crawl, cluster_templates, render_and_measure, structured_data_validate, analyze_findings, generate_report, delta_compare
    message TEXT NOT NULL,
    metadata JSONB,
    created_at TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_audit_run_events_run_id ON audit_run_events(run_id);
CREATE INDEX idx_audit_run_events_created_at ON audit_run_events(created_at);

-- Pages discovered during crawl
CREATE TABLE pages (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    site_id UUID NOT NULL REFERENCES sites(id) ON DELETE CASCADE,
    run_id UUID NOT NULL REFERENCES audit_runs(id) ON DELETE CASCADE,
    url TEXT NOT NULL,
    url_hash VARCHAR(64) NOT NULL, -- SHA256 hash for indexing
    canonical_url TEXT,
    status_code INTEGER,
    content_type VARCHAR(100),
    title TEXT,
    meta_description TEXT,
    h1 TEXT,
    robots_meta VARCHAR(100),
    x_robots_tag VARCHAR(100),
    response_ms INTEGER,
    html_hash VARCHAR(64), -- For duplicate detection
    template_cluster VARCHAR(100), -- Assigned template cluster
    depth INTEGER DEFAULT 0,
    created_at TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_pages_run_id ON pages(run_id);
CREATE INDEX idx_pages_url_hash ON pages(url_hash);
CREATE INDEX idx_pages_status_code ON pages(status_code);
CREATE INDEX idx_pages_template_cluster ON pages(template_cluster);

-- Page links (internal link graph)
CREATE TABLE page_links (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    run_id UUID NOT NULL REFERENCES audit_runs(id) ON DELETE CASCADE,
    from_url TEXT NOT NULL,
    from_url_hash VARCHAR(64) NOT NULL,
    to_url TEXT NOT NULL,
    to_url_hash VARCHAR(64) NOT NULL,
    rel VARCHAR(50),
    anchor_text TEXT,
    created_at TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_page_links_run_id ON page_links(run_id);
CREATE INDEX idx_page_links_from_url_hash ON page_links(from_url_hash);
CREATE INDEX idx_page_links_to_url_hash ON page_links(to_url_hash);

-- Page metrics (Lighthouse/Core Web Vitals)
CREATE TABLE page_metrics (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    run_id UUID NOT NULL REFERENCES audit_runs(id) ON DELETE CASCADE,
    url TEXT NOT NULL,
    url_hash VARCHAR(64) NOT NULL,
    lcp_ms INTEGER,
    cls DECIMAL(5,3),
    inp_ms INTEGER,
    ttfb_ms INTEGER,
    fcp_ms INTEGER,
    speed_index INTEGER,
    lighthouse_score INTEGER, -- 0-100
    lighthouse_json_key TEXT, -- S3 key for full JSON
    lab_timestamp TIMESTAMP NOT NULL DEFAULT NOW(),
    created_at TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_page_metrics_run_id ON page_metrics(run_id);
CREATE INDEX idx_page_metrics_url_hash ON page_metrics(url_hash);

-- Structured data validation
CREATE TABLE structured_data (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    run_id UUID NOT NULL REFERENCES audit_runs(id) ON DELETE CASCADE,
    url TEXT NOT NULL,
    url_hash VARCHAR(64) NOT NULL,
    types TEXT[], -- Array of schema.org types found
    valid BOOLEAN NOT NULL DEFAULT false,
    errors JSONB, -- Validation errors
    raw_data JSONB, -- Parsed structured data
    created_at TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_structured_data_run_id ON structured_data(run_id);
CREATE INDEX idx_structured_data_url_hash ON structured_data(url_hash);
CREATE INDEX idx_structured_data_valid ON structured_data(valid);
