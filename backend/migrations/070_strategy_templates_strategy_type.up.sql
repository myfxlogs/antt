ALTER TABLE strategy_templates
  ADD COLUMN IF NOT EXISTS strategy_type TEXT NOT NULL DEFAULT '';

CREATE INDEX IF NOT EXISTS idx_strategy_templates_user_strategy_type
  ON strategy_templates (user_id, strategy_type)
  WHERE strategy_type <> '';
