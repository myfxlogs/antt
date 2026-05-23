-- 078: Hypothesis AI conversation — rollback

ALTER TABLE research_hypothesis_ai_trace DROP COLUMN IF EXISTS turn_id;
ALTER TABLE research_hypothesis_ai_trace DROP COLUMN IF EXISTS conversation_id;
DROP TABLE IF EXISTS research_hypothesis_ai_conversation CASCADE;
