-- Sprint B: Add oos_split_ratio to backtest_runs for IS/OOS split evaluation.
ALTER TABLE backtest_runs
  ADD COLUMN IF NOT EXISTS oos_split_ratio double precision NOT NULL DEFAULT 0;
