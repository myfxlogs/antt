-- 077: Research hypothesis AI assistance — rollback

DROP TABLE IF EXISTS research_hypothesis_ai_trace CASCADE;

ALTER TABLE research_hypothesis DROP COLUMN IF EXISTS ai_assisted;
ALTER TABLE research_hypothesis DROP COLUMN IF EXISTS assistant_trace_id;
ALTER TABLE research_hypothesis DROP COLUMN IF EXISTS horizon_preset;
ALTER TABLE research_hypothesis DROP COLUMN IF EXISTS direction_preset;
ALTER TABLE research_hypothesis DROP COLUMN IF EXISTS hypothesis_schema_version;
