-- Research follow-up: after a research plan is approved, each stage the research reaches
-- (drafting, submitted to a journal, under review, ... published) is recorded here by the
-- researcher, or by staff on their behalf.
CREATE TABLE research_progress_updates (
    id           UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    request_id   UUID NOT NULL REFERENCES portal_requests(id) ON DELETE CASCADE,
    stage        VARCHAR(30) NOT NULL CHECK (stage IN (
        'started', 'data_collection', 'drafting', 'internal_review',
        'submitted', 'under_review', 'revisions', 'accepted', 'published')),
    percent      SMALLINT CHECK (percent BETWEEN 0 AND 100),
    note         TEXT,
    journal_name VARCHAR(300),
    happened_on  DATE NOT NULL,
    file_id      UUID REFERENCES portal_files(id) ON DELETE SET NULL,
    updated_by   UUID REFERENCES users(id) ON DELETE SET NULL,
    on_behalf    BOOLEAN NOT NULL DEFAULT FALSE, -- entered by staff for the researcher
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_research_progress_request ON research_progress_updates(request_id, created_at DESC);

-- Reminders already sent, so the same one is not repeated too often.
CREATE TABLE research_progress_reminders (
    request_id UUID NOT NULL REFERENCES portal_requests(id) ON DELETE CASCADE,
    kind       VARCHAR(20) NOT NULL CHECK (kind IN ('overdue', 'stale')),
    sent_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (request_id, kind)
);
