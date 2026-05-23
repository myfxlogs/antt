-- Sprint B: Add split_metrics_json to backtest_runs for IS/OOS evaluation storage.
ALTER TABLE backtest_runs
  ADD COLUMN IF NOT EXISTS split_metrics_json jsonb DEFAULT 'null'::jsonb;
