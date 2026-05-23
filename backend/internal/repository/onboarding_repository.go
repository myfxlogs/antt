package repository

import (
	"context"
	"strings"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
)

// OnboardingDismissalTaskKeys are allowed values for DismissOnboardingTask.task_key.
var OnboardingDismissalTaskKeys = map[string]struct{}{
	"connect_account":     {},
	"ai_config":           {},
	"create_strategy":     {},
	"run_backtest":        {},
	"optimize_experiment": {},
	"start_schedule":      {},
}

func NormalizeOnboardingTaskKey(raw string) string {
	return strings.ToLower(strings.TrimSpace(raw))
}

func ValidOnboardingTaskKey(k string) bool {
	_, ok := OnboardingDismissalTaskKeys[NormalizeOnboardingTaskKey(k)]
	return ok
}

type OnboardingRepository struct {
	db *sqlx.DB
}

func NewOnboardingRepository(db *sqlx.DB) *OnboardingRepository {
	return &OnboardingRepository{db: db}
}

func (r *OnboardingRepository) ListDismissedTaskKeys(ctx context.Context, userID uuid.UUID) ([]string, error) {
	if r == nil || r.db == nil {
		return nil, nil
	}
	var keys []string
	err := r.db.SelectContext(ctx, &keys,
		`SELECT task_key FROM user_onboarding_dismissals WHERE user_id = $1 ORDER BY task_key`,
		userID)
	if err != nil {
		return nil, err
	}
	return keys, nil
}

func (r *OnboardingRepository) UpsertDismissal(ctx context.Context, userID uuid.UUID, taskKey string) error {
	if r == nil || r.db == nil {
		return nil
	}
	taskKey = NormalizeOnboardingTaskKey(taskKey)
	_, err := r.db.ExecContext(ctx,
		`INSERT INTO user_onboarding_dismissals (user_id, task_key, dismissed_at)
		 VALUES ($1, $2, NOW() AT TIME ZONE 'utc')
		 ON CONFLICT (user_id, task_key) DO UPDATE SET dismissed_at = EXCLUDED.dismissed_at`,
		userID, taskKey)
	return err
}
