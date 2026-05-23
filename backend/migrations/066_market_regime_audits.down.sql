-- 066_market_regime_audits.down.sql

DROP INDEX IF EXISTS idx_regime_audits_created_at;
DROP INDEX IF EXISTS idx_regime_audits_user_id;
DROP INDEX IF EXISTS idx_regime_audits_model_id;
DROP TABLE IF EXISTS market_regime_model_audits;

ALTER TABLE market_regime_models
    DROP COLUMN IF EXISTS artifact_uri;
