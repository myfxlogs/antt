-- Sprint A: Add context_snapshot_json to strategy_experiment_candidates
-- Stores the unified BacktestContextSnapshot (proto JSON) for each candidate.
ALTER TABLE strategy_experiment_candidates
  ADD COLUMN IF NOT EXISTS context_snapshot_json jsonb DEFAULT 'null'::jsonb;
