-- P4: Agent 令牌撤销时间、审计扩展字段（母方案 §13.3 / §13.5）

ALTER TABLE agent_tokens ADD COLUMN IF NOT EXISTS revoked_at TIMESTAMPTZ;

UPDATE agent_tokens
SET revoked_at = updated_at
WHERE status = 'revoked' AND revoked_at IS NULL;

ALTER TABLE agent_audit_logs ADD COLUMN IF NOT EXISTS tool_name TEXT NOT NULL DEFAULT '';
ALTER TABLE agent_audit_logs ADD COLUMN IF NOT EXISTS scope_used TEXT NOT NULL DEFAULT '';
ALTER TABLE agent_audit_logs ADD COLUMN IF NOT EXISTS request_hash TEXT NOT NULL DEFAULT '';
ALTER TABLE agent_audit_logs ADD COLUMN IF NOT EXISTS entry_status TEXT NOT NULL DEFAULT 'ok';
ALTER TABLE agent_audit_logs ADD COLUMN IF NOT EXISTS error_code TEXT NOT NULL DEFAULT '';

UPDATE agent_audit_logs
SET
  tool_name = CASE
    WHEN NULLIF(TRIM(rpc_service), '') IS NOT NULL THEN TRIM(rpc_service) || '.' || TRIM(rpc_method)
    ELSE TRIM(rpc_method)
  END,
  scope_used = COALESCE(NULLIF(TRIM(scope), ''), ''),
  entry_status = CASE
    WHEN NULLIF(TRIM(status_code), '') IS NULL OR TRIM(status_code) IN ('ok', 'OK', '0', '200') THEN 'ok'
    ELSE 'error'
  END,
  error_code = CASE
    WHEN NULLIF(TRIM(status_code), '') IS NULL OR TRIM(status_code) IN ('ok', 'OK', '0', '200') THEN ''
    ELSE TRIM(status_code)
  END
WHERE tool_name = '';
