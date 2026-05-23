-- 077: Research factor library expansion rollback

DROP TABLE IF EXISTS research_factor_ai_trace;
DROP TABLE IF EXISTS research_factor_ai_conversation;

ALTER TABLE research_factor DROP COLUMN IF EXISTS schema_version;
ALTER TABLE research_factor DROP COLUMN IF EXISTS assistant_trace_id;
ALTER TABLE research_factor DROP COLUMN IF EXISTS ai_assisted;
ALTER TABLE research_factor DROP COLUMN IF EXISTS source;
ALTER TABLE research_factor DROP COLUMN IF EXISTS rationale;
ALTER TABLE research_factor DROP COLUMN IF EXISTS requires_kind;
ALTER TABLE research_factor DROP COLUMN IF EXISTS winsorize;
ALTER TABLE research_factor DROP COLUMN IF EXISTS neutralization;
ALTER TABLE research_factor DROP COLUMN IF EXISTS standardize;
ALTER TABLE research_factor DROP COLUMN IF EXISTS params_json;
ALTER TABLE research_factor DROP COLUMN IF EXISTS horizon;
ALTER TABLE research_factor DROP COLUMN IF EXISTS formula;
ALTER TABLE research_factor DROP COLUMN IF EXISTS display_name;
