-- P2 / P2.5: backtest explainability & risk assessment persistence (母方案 §9.4 §10.3)

ALTER TABLE backtest_runs ADD COLUMN IF NOT EXISTS engine_version TEXT;
ALTER TABLE backtest_runs ADD COLUMN IF NOT EXISTS strategy_metadata_json JSONB;
ALTER TABLE backtest_runs ADD COLUMN IF NOT EXISTS parameter_snapshot_json JSONB;
ALTER TABLE backtest_runs ADD COLUMN IF NOT EXISTS market_window_snapshot_json JSONB;
ALTER TABLE backtest_runs ADD COLUMN IF NOT EXISTS risk_assessment_json JSONB;
ALTER TABLE backtest_runs ADD COLUMN IF NOT EXISTS reproducibility_key TEXT;
ALTER TABLE backtest_runs ADD COLUMN IF NOT EXISTS failure_category TEXT;
