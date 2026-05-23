DROP INDEX IF EXISTS idx_strategy_experiments_status_created;
ALTER TABLE strategy_experiments DROP COLUMN IF EXISTS range_days;
ALTER TABLE strategy_experiments DROP COLUMN IF EXISTS initial_capital;
ALTER TABLE strategy_experiments DROP COLUMN IF EXISTS timeframe;
ALTER TABLE strategy_experiments DROP COLUMN IF EXISTS symbol;
ALTER TABLE strategy_experiments DROP COLUMN IF EXISTS account_id;
