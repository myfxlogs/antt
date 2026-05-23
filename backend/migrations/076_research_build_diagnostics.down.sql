-- Rollback 076
ALTER TABLE research_dataset DROP COLUMN IF EXISTS build_diagnostics_id;
DROP TABLE IF EXISTS research_dataset_build_diagnostics CASCADE;
