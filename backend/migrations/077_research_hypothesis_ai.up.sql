-- 077: Research hypothesis AI assistance & schema extensions
-- Documents: docs/量化研究落地/借鉴/假设.md §12

-- ── Add new columns to research_hypothesis ──
ALTER TABLE research_hypothesis ADD COLUMN IF NOT EXISTS ai_assisted BOOLEAN NOT NULL DEFAULT false;
ALTER TABLE research_hypothesis ADD COLUMN IF NOT EXISTS assistant_trace_id TEXT DEFAULT '';
ALTER TABLE research_hypothesis ADD COLUMN IF NOT EXISTS horizon_preset TEXT NOT NULL DEFAULT '';
ALTER TABLE research_hypothesis ADD COLUMN IF NOT EXISTS direction_preset TEXT NOT NULL DEFAULT '';
ALTER TABLE research_hypothesis ADD COLUMN IF NOT EXISTS hypothesis_schema_version TEXT NOT NULL DEFAULT '1.0';

-- ── research_hypothesis_ai_trace ──
CREATE TABLE IF NOT EXISTS research_hypothesis_ai_trace (
  trace_id         TEXT PRIMARY KEY DEFAULT 'trace_' || gen_random_uuid()::text,
  owner_id         UUID NOT NULL,
  hypothesis_id    TEXT,
  request_type     TEXT NOT NULL,    -- AssistHypothesis|RefineEconomicRationale|ExplainHorizon|ExplainDirection
  user_input       TEXT NOT NULL DEFAULT '',
  context_summary  TEXT NOT NULL DEFAULT '',
  model_name       TEXT NOT NULL DEFAULT '',
  model_provider   TEXT NOT NULL DEFAULT '',
  prompt_version   TEXT NOT NULL DEFAULT '1.0',
  response_summary TEXT NOT NULL DEFAULT '',
  source_notes     TEXT NOT NULL DEFAULT '',
  warnings         TEXT[] NOT NULL DEFAULT '{}',
  accepted_fields  TEXT[] NOT NULL DEFAULT '{}',
  created_at       TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_research_hypothesis_ai_trace_owner ON research_hypothesis_ai_trace(owner_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_research_hypothesis_ai_trace_hypothesis ON research_hypothesis_ai_trace(hypothesis_id);
CREATE INDEX IF NOT EXISTS idx_research_hypothesis_ai_trace_type ON research_hypothesis_ai_trace(request_type);
