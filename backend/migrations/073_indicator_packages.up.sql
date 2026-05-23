CREATE TABLE IF NOT EXISTS indicator_packages (
    id            UUID PRIMARY KEY,
    user_id       UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    name          TEXT NOT NULL,
    version       TEXT NOT NULL DEFAULT '1.0.0',
    dsl_json      JSONB NOT NULL DEFAULT '{}',
    output_keys   TEXT[] NOT NULL DEFAULT '{}',
    status        TEXT NOT NULL DEFAULT 'draft',
    review_status TEXT NOT NULL DEFAULT 'pending',
    visibility    TEXT NOT NULL DEFAULT 'private',
    license_type  TEXT NOT NULL DEFAULT 'free',
    price         DOUBLE PRECISION,
    rating_summary TEXT,
    clone_count   INTEGER NOT NULL DEFAULT 0,
    description   TEXT NOT NULL DEFAULT '',
    created_by    UUID NOT NULL,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    activated_at  TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_indicator_packages_user ON indicator_packages(user_id);
CREATE INDEX IF NOT EXISTS idx_indicator_packages_visibility ON indicator_packages(visibility);
CREATE INDEX IF NOT EXISTS idx_indicator_packages_status ON indicator_packages(status);
