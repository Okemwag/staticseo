-- Findings
CREATE TABLE findings (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    run_id UUID NOT NULL REFERENCES audit_runs(id) ON DELETE CASCADE,
    site_id UUID NOT NULL REFERENCES sites(id) ON DELETE CASCADE,
    org_id UUID NOT NULL REFERENCES orgs(id) ON DELETE CASCADE,
    category VARCHAR(100) NOT NULL, -- crawlability, canonicalization, performance, structured_data, internal_linking
    code VARCHAR(100) NOT NULL, -- Unique finding code
    severity VARCHAR(20) NOT NULL, -- critical, high, medium, low
    title TEXT NOT NULL,
    description TEXT NOT NULL,
    evidence JSONB NOT NULL, -- Evidence data (headers, metrics, etc)
    affected_count INTEGER NOT NULL DEFAULT 0,
    sample_urls TEXT[], -- Sample affected URLs
    impact_score DECIMAL(5,2) NOT NULL DEFAULT 0, -- 0-10
    effort_score DECIMAL(5,2) NOT NULL DEFAULT 0, -- 0-10 (lower = easier)
    priority_score DECIMAL(5,2) NOT NULL DEFAULT 0, -- Calculated priority
    created_at TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_findings_run_id ON findings(run_id);
CREATE INDEX idx_findings_site_id ON findings(site_id);
CREATE INDEX idx_findings_org_id ON findings(org_id);
CREATE INDEX idx_findings_severity ON findings(severity);
CREATE INDEX idx_findings_priority_score ON findings(priority_score DESC);
CREATE INDEX idx_findings_category ON findings(category);

-- Recommendations
CREATE TABLE recommendations (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    run_id UUID NOT NULL REFERENCES audit_runs(id) ON DELETE CASCADE,
    title TEXT NOT NULL,
    rationale TEXT NOT NULL,
    steps JSONB NOT NULL, -- Array of step objects
    related_finding_ids UUID[], -- Related finding IDs
    priority_score DECIMAL(5,2) NOT NULL DEFAULT 0,
    created_at TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_recommendations_run_id ON recommendations(run_id);
CREATE INDEX idx_recommendations_priority_score ON recommendations(priority_score DESC);
