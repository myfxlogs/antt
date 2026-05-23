-- 078: Hypothesis AI multi-round conversation support
-- Documents: docs/量化研究落地/补充/假设.md §12

-- ── research_hypothesis_ai_conversation ──
CREATE TABLE IF NOT EXISTS research_hypothesis_ai_conversation (
  conversation_id      TEXT PRIMARY KEY DEFAULT 'conv_' || gen_random_uuid()::text,
  owner_id             UUID NOT NULL,
  status               TEXT NOT NULL DEFAULT 'active' CHECK (status IN ('active','finalized','abandoned','expired')),
  working_draft        JSONB NOT NULL DEFAULT '{}',
  last_missing_fields  TEXT[] NOT NULL DEFAULT '{}',
  last_source_notes    TEXT NOT NULL DEFAULT '',
  last_warnings        TEXT[] NOT NULL DEFAULT '{}',
  created_at           TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at           TIMESTAMPTZ NOT NULL DEFAULT now(),
  closed_at            TIMESTAMPTZ
);
CREATE INDEX IF NOT EXISTS idx_research_hypothesis_ai_conv_owner ON research_hypothesis_ai_conversation(owner_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_research_hypothesis_ai_conv_status ON research_hypothesis_ai_conversation(status) WHERE status = 'active';

-- ── Add conversation tracking to ai_trace ──
ALTER TABLE research_hypothesis_ai_trace ADD COLUMN IF NOT EXISTS conversation_id TEXT DEFAULT '';
ALTER TABLE research_hypothesis_ai_trace ADD COLUMN IF NOT EXISTS turn_id TEXT DEFAULT '';
CREATE INDEX IF NOT EXISTS idx_research_hypothesis_ai_trace_conv ON research_hypothesis_ai_trace(conversation_id, turn_id);
