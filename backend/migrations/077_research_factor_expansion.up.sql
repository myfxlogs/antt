-- 077: Research factor library expansion — extended fields, AI conversation, AI trace
-- Documents: docs/量化研究落地/补充/因子库.md

-- ── Extend research_factor ──
ALTER TABLE research_factor ADD COLUMN IF NOT EXISTS display_name TEXT NOT NULL DEFAULT '';
ALTER TABLE research_factor ADD COLUMN IF NOT EXISTS formula TEXT NOT NULL DEFAULT '';
ALTER TABLE research_factor ADD COLUMN IF NOT EXISTS horizon TEXT NOT NULL DEFAULT '';
ALTER TABLE research_factor ADD COLUMN IF NOT EXISTS params_json JSONB NOT NULL DEFAULT '{}';
ALTER TABLE research_factor ADD COLUMN IF NOT EXISTS standardize TEXT NOT NULL DEFAULT 'none';
ALTER TABLE research_factor ADD COLUMN IF NOT EXISTS neutralization TEXT[] NOT NULL DEFAULT '{}';
ALTER TABLE research_factor ADD COLUMN IF NOT EXISTS winsorize DOUBLE PRECISION[] NOT NULL DEFAULT '{}';
ALTER TABLE research_factor ADD COLUMN IF NOT EXISTS requires_kind TEXT NOT NULL DEFAULT '';
ALTER TABLE research_factor ADD COLUMN IF NOT EXISTS rationale TEXT NOT NULL DEFAULT '';
ALTER TABLE research_factor ADD COLUMN IF NOT EXISTS source TEXT NOT NULL DEFAULT 'manual';
ALTER TABLE research_factor ADD COLUMN IF NOT EXISTS ai_assisted BOOLEAN NOT NULL DEFAULT FALSE;
ALTER TABLE research_factor ADD COLUMN IF NOT EXISTS assistant_trace_id TEXT NOT NULL DEFAULT '';
ALTER TABLE research_factor ADD COLUMN IF NOT EXISTS schema_version TEXT NOT NULL DEFAULT '2.0';

-- ── AI conversation table ──
CREATE TABLE IF NOT EXISTS research_factor_ai_conversation (
  conversation_id TEXT PRIMARY KEY,
  owner_id UUID NOT NULL,
  status TEXT NOT NULL DEFAULT 'active' CHECK (status IN ('active','finalized','abandoned','expired')),
  working_draft JSONB NOT NULL DEFAULT '{}',
  last_missing_fields TEXT[] NOT NULL DEFAULT '{}',
  last_questions TEXT[] NOT NULL DEFAULT '{}',
  last_warnings TEXT[] NOT NULL DEFAULT '{}',
  last_source_notes TEXT NOT NULL DEFAULT '',
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_rfac_ai_conv_owner ON research_factor_ai_conversation(owner_id, updated_at DESC);
CREATE INDEX IF NOT EXISTS idx_rfac_ai_conv_status ON research_factor_ai_conversation(status) WHERE status = 'active';

-- ── AI trace table ──
CREATE TABLE IF NOT EXISTS research_factor_ai_trace (
  trace_id TEXT PRIMARY KEY,
  owner_id UUID NOT NULL,
  factor_id TEXT NOT NULL DEFAULT '',
  conversation_id TEXT NOT NULL DEFAULT '',
  turn_id TEXT NOT NULL DEFAULT '',
  request_type TEXT NOT NULL,
  user_input TEXT NOT NULL DEFAULT '',
  context_summary TEXT NOT NULL DEFAULT '',
  model_provider TEXT NOT NULL DEFAULT '',
  model_name TEXT NOT NULL DEFAULT '',
  prompt_version TEXT NOT NULL DEFAULT '1.0',
  response_summary TEXT NOT NULL DEFAULT '',
  source_notes TEXT NOT NULL DEFAULT '',
  warnings TEXT[] NOT NULL DEFAULT '{}',
  accepted_fields TEXT[] NOT NULL DEFAULT '{}',
  created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_rfac_ai_trace_owner ON research_factor_ai_trace(owner_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_rfac_ai_trace_factor ON research_factor_ai_trace(factor_id);
CREATE INDEX IF NOT EXISTS idx_rfac_ai_trace_conv ON research_factor_ai_trace(conversation_id, turn_id);
