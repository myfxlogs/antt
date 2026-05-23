-- 076: Research dataset build diagnostics table
-- Tracks per-dataset build diagnostics for audit, debugging, and user-facing error messages.
CREATE TABLE IF NOT EXISTS research_dataset_build_diagnostics (
  id               UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id          UUID NOT NULL,
  account_id       UUID NOT NULL,
  dataset_id       UUID NOT NULL REFERENCES research_dataset(id) ON DELETE CASCADE,
  symbol           TEXT NOT NULL DEFAULT '',
  timeframe        TEXT NOT NULL DEFAULT '',
  requested_from   TIMESTAMPTZ NOT NULL,
  requested_to     TIMESTAMPTZ NOT NULL,
  source_path      TEXT NOT NULL DEFAULT '',
  db_rows          INT NOT NULL DEFAULT 0,
  remote_attempted BOOLEAN NOT NULL DEFAULT false,
  remote_rows      INT NOT NULL DEFAULT 0,
  status           TEXT NOT NULL DEFAULT 'ok' CHECK (status IN ('ok','partial','failed')),
  error_code       TEXT NOT NULL DEFAULT '',
  error_message    TEXT NOT NULL DEFAULT '',
  diagnostics_json JSONB NOT NULL DEFAULT '{}',
  created_at       TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_build_diag_dataset ON research_dataset_build_diagnostics(dataset_id);
CREATE INDEX IF NOT EXISTS idx_build_diag_user ON research_dataset_build_diagnostics(user_id, created_at DESC);

-- Add build_diagnostics_id reference to research_dataset
ALTER TABLE research_dataset ADD COLUMN IF NOT EXISTS build_diagnostics_id UUID;
CREATE INDEX IF NOT EXISTS idx_research_dataset_build_diag ON research_dataset(build_diagnostics_id);
