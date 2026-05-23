-- 065_market_regime_models.down.sql

ALTER TABLE backtest_runs
    DROP COLUMN IF EXISTS regime_analysis;

ALTER TABLE market_regimes
    DROP COLUMN IF EXISTS inference_source,
    DROP COLUMN IF EXISTS model_id;

DROP INDEX IF EXISTS idx_market_regimes_model_id;
DROP INDEX IF EXISTS idx_market_regime_models_one_active;
DROP INDEX IF EXISTS idx_market_regime_models_type_status;
DROP INDEX IF EXISTS idx_market_regime_models_user_status;

DROP TABLE IF EXISTS market_regime_models;
