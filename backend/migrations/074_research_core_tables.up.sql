-- 074: Research platform core tables (M1-M8 data model)
-- Documents: 02-MT数据拉取与数据层, 03-因子与信号引擎, 04-多因子组合与模型, 05-回测稳健性与治理, 06-注册中心与ConnectRPC契约

-- ── research_dataset ──
CREATE TABLE IF NOT EXISTS research_dataset (
  id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id         UUID NOT NULL,
  kind            TEXT NOT NULL CHECK (kind IN ('SINGLE','PANEL','UNIVERSE')),
  account_id      UUID NOT NULL,
  universe_id     UUID,
  symbols         TEXT[] NOT NULL DEFAULT '{}',
  timeframe       TEXT NOT NULL,
  secondary_tfs   TEXT[] NOT NULL DEFAULT '{}',
  range_from      TIMESTAMPTZ NOT NULL,
  range_to        TIMESTAMPTZ NOT NULL,
  row_count       INT NOT NULL DEFAULT 0,
  per_symbol_rows JSONB NOT NULL DEFAULT '{}',
  sha256          TEXT NOT NULL DEFAULT '',
  warnings        JSONB NOT NULL DEFAULT '[]',
  data_quality    JSONB NOT NULL DEFAULT '{}',
  cost_profile    JSONB NOT NULL DEFAULT '{}',
  canonical_clock TEXT NOT NULL DEFAULT 'utc',
  hypothesis_id   TEXT,
  built_at        TIMESTAMPTZ NOT NULL DEFAULT now(),
  invalidated_at  TIMESTAMPTZ,
  invalidated_reason TEXT,
  created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_research_dataset_user_kind ON research_dataset(user_id, kind);
CREATE INDEX IF NOT EXISTS idx_research_dataset_universe ON research_dataset(universe_id);
CREATE INDEX IF NOT EXISTS idx_research_dataset_hypothesis ON research_dataset(hypothesis_id);
CREATE INDEX IF NOT EXISTS idx_research_dataset_invalidated ON research_dataset(invalidated_at) WHERE invalidated_at IS NOT NULL;

-- ── research_universe ──
CREATE TABLE IF NOT EXISTS research_universe (
  id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  name        TEXT NOT NULL,
  owner_id    UUID NOT NULL,
  account_id  UUID NOT NULL,
  spec        JSONB NOT NULL DEFAULT '{}',
  created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
  UNIQUE(owner_id, name)
);
CREATE INDEX IF NOT EXISTS idx_research_universe_owner ON research_universe(owner_id);

-- ── research_hypothesis ──
CREATE TABLE IF NOT EXISTS research_hypothesis (
  hypothesis_id       TEXT PRIMARY KEY DEFAULT 'hyp_' || gen_random_uuid()::text,
  title               TEXT NOT NULL,
  description         TEXT NOT NULL DEFAULT '',
  economic_rationale  TEXT NOT NULL CHECK (length(economic_rationale) >= 30),
  target_universe     JSONB NOT NULL DEFAULT '{}',
  target_horizon      TEXT NOT NULL,
  expected_direction  TEXT NOT NULL DEFAULT '',
  success_criteria    JSONB NOT NULL DEFAULT '{}',
  owner_id            UUID NOT NULL,
  is_archived         BOOLEAN NOT NULL DEFAULT false,
  created_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at          TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_research_hypothesis_owner ON research_hypothesis(owner_id);
CREATE INDEX IF NOT EXISTS idx_research_hypothesis_archived ON research_hypothesis(is_archived) WHERE is_archived = false;

-- ── research_factor ──
CREATE TABLE IF NOT EXISTS research_factor (
  factor_id   TEXT PRIMARY KEY,
  kind        TEXT NOT NULL DEFAULT 'TIME_SERIES' CHECK (kind IN ('TIME_SERIES','CROSS_SECTION')),
  category    TEXT NOT NULL,
  spec        JSONB NOT NULL,
  status      TEXT NOT NULL DEFAULT 'draft' CHECK (status IN ('draft','tested','reviewed','approved','paper_pending','production_approved','deprecated')),
  owner_id    UUID NOT NULL,
  created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_research_factor_status ON research_factor(status);
CREATE INDEX IF NOT EXISTS idx_research_factor_kind ON research_factor(kind);
CREATE INDEX IF NOT EXISTS idx_research_factor_owner ON research_factor(owner_id);

-- ── research_factor_test ──
CREATE TABLE IF NOT EXISTS research_factor_test (
  id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  factor_id       TEXT NOT NULL REFERENCES research_factor(factor_id),
  hypothesis_id   TEXT,
  dataset_id      UUID NOT NULL,
  task_id         TEXT,
  metrics         JSONB NOT NULL,
  verdict         TEXT NOT NULL DEFAULT 'failed',
  created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_research_factor_test_factor ON research_factor_test(factor_id, created_at DESC);

-- ── research_signal ──
CREATE TABLE IF NOT EXISTS research_signal (
  signal_id       TEXT PRIMARY KEY,
  base_factor_id  TEXT NOT NULL,
  spec            JSONB NOT NULL,
  status          TEXT NOT NULL DEFAULT 'draft' CHECK (status IN ('draft','reviewed','approved','deprecated')),
  owner_id        UUID NOT NULL,
  created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_research_signal_status ON research_signal(status);
CREATE INDEX IF NOT EXISTS idx_research_signal_factor ON research_signal(base_factor_id);

-- ── research_signal_test ──
CREATE TABLE IF NOT EXISTS research_signal_test (
  id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  signal_id       TEXT NOT NULL REFERENCES research_signal(signal_id),
  hypothesis_id   TEXT,
  dataset_id      UUID NOT NULL,
  task_id         TEXT,
  metrics         JSONB NOT NULL,
  verdict         TEXT NOT NULL DEFAULT 'failed',
  created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_research_signal_test_signal ON research_signal_test(signal_id, created_at DESC);

-- ── research_model ──
CREATE TABLE IF NOT EXISTS research_model (
  model_id    TEXT PRIMARY KEY,
  version     TEXT NOT NULL DEFAULT '1.0.0',
  type        TEXT NOT NULL CHECK (type IN ('regression','classification')),
  feature_set JSONB NOT NULL DEFAULT '[]',
  artifact    JSONB NOT NULL DEFAULT '{}',
  blob_uri    TEXT,
  status      TEXT NOT NULL DEFAULT 'draft' CHECK (status IN ('draft','tested','reviewed','approved','paper_pending','production_approved','deprecated')),
  owner_id    UUID NOT NULL,
  created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_research_model_status ON research_model(status);
CREATE INDEX IF NOT EXISTS idx_research_model_owner ON research_model(owner_id);

-- ── research_model_train ──
CREATE TABLE IF NOT EXISTS research_model_train (
  id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  model_id        TEXT NOT NULL REFERENCES research_model(model_id),
  hypothesis_id   TEXT,
  dataset_id      UUID NOT NULL,
  task_id         TEXT,
  artifact        JSONB NOT NULL DEFAULT '{}',
  metrics         JSONB NOT NULL DEFAULT '{}',
  verdict         TEXT NOT NULL DEFAULT 'failed',
  created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_research_model_train_model ON research_model_train(model_id, created_at DESC);

-- ── research_robustness_report ──
CREATE TABLE IF NOT EXISTS research_robustness_report (
  robustness_id   UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  subject_kind    TEXT NOT NULL,
  subject_id      TEXT NOT NULL,
  hypothesis_id   TEXT,
  dataset_id      UUID NOT NULL,
  task_id         TEXT,
  report_json     JSONB NOT NULL DEFAULT '{}',
  verdict         TEXT NOT NULL DEFAULT 'failed',
  created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_research_robustness_subject ON research_robustness_report(subject_kind, subject_id, created_at DESC);

-- ── research_report ──
CREATE TABLE IF NOT EXISTS research_report (
  report_id       UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  report_type     TEXT NOT NULL CHECK (report_type IN ('single_factor','robustness','model','portfolio','comparison')),
  bundle_id       TEXT,
  subject_kind    TEXT,
  subject_id      TEXT,
  hypothesis_id   TEXT,
  dataset_id      UUID,
  metrics_json    JSONB NOT NULL DEFAULT '{}',
  summary_text    TEXT DEFAULT '',
  schema_version  TEXT NOT NULL DEFAULT '1.0',
  owner_id        UUID NOT NULL,
  created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_research_report_type ON research_report(report_type, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_research_report_subject ON research_report(subject_kind, subject_id);

-- ── research_trial_counter ──
CREATE TABLE IF NOT EXISTS research_trial_counter (
  scope_key   TEXT PRIMARY KEY,
  trials      INT NOT NULL DEFAULT 0,
  updated_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- ── research_audit_log ──
CREATE TABLE IF NOT EXISTS research_audit_log (
  id           BIGSERIAL PRIMARY KEY,
  prev_hash    TEXT NOT NULL DEFAULT '',
  curr_hash    TEXT NOT NULL,
  actor_id     UUID NOT NULL,
  action       TEXT NOT NULL,
  subject_kind TEXT NOT NULL,
  subject_id   TEXT NOT NULL,
  payload      JSONB NOT NULL DEFAULT '{}',
  created_at   TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_research_audit_log_subject ON research_audit_log(subject_kind, subject_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_research_audit_log_actor ON research_audit_log(actor_id, created_at DESC);

-- ── research_task ──
CREATE TABLE IF NOT EXISTS research_task (
  task_id       UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  kind          TEXT NOT NULL CHECK (kind IN ('dataset_build','factor_test','signal_test','model_train','robustness','paper_trading')),
  status        TEXT NOT NULL DEFAULT 'queued' CHECK (status IN ('queued','running','succeeded','failed','cancelled')),
  subject_kind  TEXT,
  subject_id    TEXT,
  hypothesis_id TEXT,
  owner_id      UUID NOT NULL,
  error_msg     TEXT,
  created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
  finished_at   TIMESTAMPTZ,
  started_at    TIMESTAMPTZ
);
CREATE INDEX IF NOT EXISTS idx_research_task_owner ON research_task(owner_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_research_task_status ON research_task(status) WHERE status IN ('queued','running');

-- ── research_feature_set ──
CREATE TABLE IF NOT EXISTS research_feature_set (
  id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  name        TEXT NOT NULL,
  factor_ids  TEXT[] NOT NULL DEFAULT '{}',
  description TEXT DEFAULT '',
  status      TEXT NOT NULL DEFAULT 'draft' CHECK (status IN ('draft','reviewed','approved','deprecated')),
  owner_id    UUID NOT NULL,
  created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
  UNIQUE(owner_id, name)
);
CREATE INDEX IF NOT EXISTS idx_research_feature_set_owner ON research_feature_set(owner_id);

-- ── research_lineage ──
CREATE TABLE IF NOT EXISTS research_lineage (
  id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  node_kind       TEXT NOT NULL,  -- raw | cleaned | feature | factor | signal | model | strategy | live
  node_id         TEXT NOT NULL,
  parent_node_kind TEXT,
  parent_node_id   TEXT,
  data_hash       TEXT,
  git_commit      TEXT,
  created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_research_lineage_node ON research_lineage(node_kind, node_id);
CREATE INDEX IF NOT EXISTS idx_research_lineage_parent ON research_lineage(parent_node_kind, parent_node_id);

-- ── research_experiment_run ──
CREATE TABLE IF NOT EXISTS research_experiment_run (
  id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  experiment_id   TEXT NOT NULL,
  task_id         TEXT,
  params_json     JSONB NOT NULL DEFAULT '{}',
  metrics_json    JSONB NOT NULL DEFAULT '{}',
  data_hash       TEXT,
  image_digest    TEXT,
  git_commit      TEXT,
  owner_id        UUID NOT NULL,
  created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_research_experiment_run ON research_experiment_run(experiment_id, created_at DESC);

-- ── research_paper_trading ──
CREATE TABLE IF NOT EXISTS research_paper_trading (
  id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  subject_kind    TEXT NOT NULL,
  subject_id      TEXT NOT NULL,
  hypothesis_id   TEXT,
  start_at        TIMESTAMPTZ NOT NULL,
  end_at          TIMESTAMPTZ,
  metrics_json    JSONB NOT NULL DEFAULT '{}',
  bias_vs_backtest_json JSONB DEFAULT '{}',
  status          TEXT NOT NULL DEFAULT 'running' CHECK (status IN ('running','completed','failed','cancelled')),
  created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_research_paper_trading_subject ON research_paper_trading(subject_kind, subject_id);
CREATE INDEX IF NOT EXISTS idx_research_paper_trading_status ON research_paper_trading(status);
