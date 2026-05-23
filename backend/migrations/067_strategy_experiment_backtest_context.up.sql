-- Strategy experiments: persisted backtest context for async worker (real batch backtests).
ALTER TABLE strategy_experiments
    ADD COLUMN IF NOT EXISTS account_id UUID REFERENCES mt_accounts(id) ON DELETE SET NULL,
    ADD COLUMN IF NOT EXISTS symbol TEXT NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS timeframe TEXT NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS initial_capital DOUBLE PRECISION NOT NULL DEFAULT 10000,
    ADD COLUMN IF NOT EXISTS range_days INTEGER NOT NULL DEFAULT 90;

CREATE INDEX IF NOT EXISTS idx_strategy_experiments_status_created
    ON strategy_experiments (status, created_at ASC);
