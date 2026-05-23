-- 075: Research dataset bars storage (frozen snapshot)
CREATE TABLE IF NOT EXISTS research_dataset_bars (
  id          BIGSERIAL PRIMARY KEY,
  dataset_id  UUID NOT NULL REFERENCES research_dataset(id) ON DELETE CASCADE,
  symbol      TEXT NOT NULL,
  timeframe   TEXT NOT NULL,
  open_time   TIMESTAMPTZ NOT NULL,
  close_time  TIMESTAMPTZ,
  open_price  DOUBLE PRECISION NOT NULL,
  high_price  DOUBLE PRECISION NOT NULL,
  low_price   DOUBLE PRECISION NOT NULL,
  close_price DOUBLE PRECISION NOT NULL,
  tick_volume BIGINT DEFAULT 0,
  created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_research_dataset_bars_ds ON research_dataset_bars(dataset_id, open_time);
