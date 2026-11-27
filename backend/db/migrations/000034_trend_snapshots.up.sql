-- Research trends computed from the university's OpenAlex works (topics per period, with
-- the works behind each count). Refreshed daily; the latest row is served.
CREATE TABLE trend_snapshots (
    id           BIGSERIAL PRIMARY KEY,
    generated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    data         JSONB NOT NULL
);
CREATE INDEX idx_trend_snapshots_generated ON trend_snapshots(generated_at DESC);
