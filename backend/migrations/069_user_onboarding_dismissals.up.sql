CREATE TABLE IF NOT EXISTS user_onboarding_dismissals (
  user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  task_key TEXT NOT NULL,
  dismissed_at TIMESTAMPTZ NOT NULL DEFAULT (NOW() AT TIME ZONE 'utc'),
  PRIMARY KEY (user_id, task_key)
);

CREATE INDEX IF NOT EXISTS idx_user_onboarding_dismissals_user_id ON user_onboarding_dismissals(user_id);
