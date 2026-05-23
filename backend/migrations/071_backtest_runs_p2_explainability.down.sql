ALTER TABLE backtest_runs DROP COLUMN IF EXISTS engine_version;
ALTER TABLE backtest_runs DROP COLUMN IF EXISTS strategy_metadata_json;
ALTER TABLE backtest_runs DROP COLUMN IF EXISTS parameter_snapshot_json;
ALTER TABLE backtest_runs DROP COLUMN IF EXISTS market_window_snapshot_json;
ALTER TABLE backtest_runs DROP COLUMN IF EXISTS risk_assessment_json;
ALTER TABLE backtest_runs DROP COLUMN IF EXISTS reproducibility_key;
ALTER TABLE backtest_runs DROP COLUMN IF EXISTS failure_category;
