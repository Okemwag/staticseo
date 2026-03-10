-- Report artifacts
CREATE TABLE report_artifacts (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    run_id UUID NOT NULL REFERENCES audit_runs(id) ON DELETE CASCADE,
    pdf_url TEXT,
    pdf_storage_key TEXT,
    html_snapshot_url TEXT,
    html_storage_key TEXT,
    file_size_bytes BIGINT,
    created_at TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_report_artifacts_run_id ON report_artifacts(run_id);

-- Share links (public read-only report access)
CREATE TABLE share_links (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    run_id UUID NOT NULL REFERENCES audit_runs(id) ON DELETE CASCADE,
    token VARCHAR(64) NOT NULL UNIQUE,
    expires_at TIMESTAMP,
    view_count INTEGER DEFAULT 0,
    last_viewed_at TIMESTAMP,
    created_at TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_share_links_run_id ON share_links(run_id);
CREATE INDEX idx_share_links_token ON share_links(token);
CREATE INDEX idx_share_links_expires_at ON share_links(expires_at);

-- Run deltas (comparison with previous run)
CREATE TABLE run_deltas (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    run_id UUID NOT NULL REFERENCES audit_runs(id) ON DELETE CASCADE,
    prev_run_id UUID NOT NULL REFERENCES audit_runs(id) ON DELETE CASCADE,
    summary JSONB NOT NULL, -- Improvements, regressions, new issues
    created_at TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_run_deltas_run_id ON run_deltas(run_id);
CREATE INDEX idx_run_deltas_prev_run_id ON run_deltas(prev_run_id);
