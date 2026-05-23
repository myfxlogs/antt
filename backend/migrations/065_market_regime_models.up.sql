-- 065_market_regime_models.up.sql
-- Market regime model configuration, version management, and cross-service integration

-- 1. Model versions master table
CREATE TABLE IF NOT EXISTS market_regime_models (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id UUID,
    name TEXT NOT NULL,
    version TEXT NOT NULL,
    model_type TEXT NOT NULL DEFAULT 'rule',
    status TEXT NOT NULL DEFAULT 'draft',
    config_json JSONB NOT NULL DEFAULT '{}'::jsonb,
    feature_schema_json JSONB NOT NULL DEFAULT '{}'::jsonb,
    label_schema_json JSONB NOT NULL DEFAULT '{}'::jsonb,
    metrics_json JSONB NOT NULL DEFAULT '{}'::jsonb,
    description TEXT NOT NULL DEFAULT '',
    created_by UUID,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    activated_at TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_market_regime_models_user_status ON market_regime_models(user_id, status);
CREATE INDEX IF NOT EXISTS idx_market_regime_models_type_status ON market_regime_models(model_type, status);

-- Partial unique index: at most one active model per user (system-wide if user_id IS NULL)
CREATE UNIQUE INDEX IF NOT EXISTS idx_market_regime_models_one_active
    ON market_regime_models(user_id, status)
    WHERE status = 'active';

-- 2. Seed default rule-v1 as the built-in active model (system model, user_id IS NULL)
INSERT INTO market_regime_models (user_id, name, version, model_type, status, config_json, description, created_by)
VALUES (
    NULL,
    'System Default Rule',
    'rule-v1',
    'rule',
    'active',
    '{
        "trend_efficiency_threshold": 0.45,
        "trend_return_threshold": 0.01,
        "high_volatility_threshold": 0.018,
        "average_range_threshold": 0.025,
        "confidence_base": 0.5,
        "confidence_efficiency_weight": 0.35,
        "confidence_volatility_weight": 8,
        "confidence_cap": 0.95
    }'::jsonb,
    'Built-in rule-based market regime detection model. Replaces previously hardcoded rule-v1 logic.',
    NULL
)
ON CONFLICT DO NOTHING;

-- 3. Extend market_regimes with model_id and inference_source
ALTER TABLE market_regimes
    ADD COLUMN IF NOT EXISTS model_id UUID,
    ADD COLUMN IF NOT EXISTS inference_source TEXT NOT NULL DEFAULT 'backend_rule';

CREATE INDEX IF NOT EXISTS idx_market_regimes_model_id ON market_regimes(model_id);

-- 4. Extend backtest_runs with regime_analysis
ALTER TABLE backtest_runs
    ADD COLUMN IF NOT EXISTS regime_analysis JSONB;
