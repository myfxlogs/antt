-- 066_market_regime_audits.up.sql
-- Add artifact_uri column, create audit table, and complete Phase 2 remaining items

-- 1. Add artifact_uri to market_regime_models
ALTER TABLE market_regime_models
    ADD COLUMN IF NOT EXISTS artifact_uri TEXT NOT NULL DEFAULT '';

-- 2. Create audit table
CREATE TABLE IF NOT EXISTS market_regime_model_audits (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id UUID,
    model_id UUID NOT NULL REFERENCES market_regime_models(id) ON DELETE CASCADE,
    action TEXT NOT NULL,
    before_json JSONB,
    after_json JSONB,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_regime_audits_model_id ON market_regime_model_audits(model_id);
CREATE INDEX IF NOT EXISTS idx_regime_audits_user_id ON market_regime_model_audits(user_id);
CREATE INDEX IF NOT EXISTS idx_regime_audits_created_at ON market_regime_model_audits(created_at);
