DROP INDEX IF EXISTS idx_strategy_templates_user_strategy_type;
ALTER TABLE strategy_templates DROP COLUMN IF EXISTS strategy_type;
