package repository

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
)

var (
	ErrStrategyExperimentNotFound  = errors.New("strategy experiment not found")
	ErrExperimentCandidateNotFound = errors.New("strategy experiment candidate not found")
)

type StrategyExperiment struct {
	ID                     uuid.UUID      `db:"id"`
	UserID                 uuid.UUID      `db:"user_id"`
	BaseTemplateID         *uuid.UUID     `db:"base_template_id"`
	Status                 string         `db:"status"`
	ParameterSpace         []byte         `db:"parameter_space"`
	SearchMethod           string         `db:"search_method"`
	MaxCandidates          int            `db:"max_candidates"`
	Objective              string         `db:"objective"`
	MarketRegimeRef        string         `db:"market_regime_ref"`
	DetectedRegimeSnapshot sql.NullString `db:"detected_regime_snapshot"`
	BestCandidateID        *uuid.UUID     `db:"best_candidate_id"`
	JobID                  *uuid.UUID     `db:"job_id"`
	AccountID              *uuid.UUID     `db:"account_id"`
	Symbol                 string         `db:"symbol"`
	Timeframe              string         `db:"timeframe"`
	InitialCapital         float64        `db:"initial_capital"`
	RangeDays              int            `db:"range_days"`
	CreatedAt              time.Time      `db:"created_at"`
	FinishedAt             *time.Time     `db:"finished_at"`
}

type StrategyExperimentCandidate struct {
	ID                  uuid.UUID  `db:"id"`
	ExperimentID        uuid.UUID  `db:"experiment_id"`
	Parameters          []byte     `db:"parameters"`
	DraftCodeRef        string     `db:"draft_code_ref"`
	BacktestRunID       *uuid.UUID `db:"backtest_run_id"`
	Score               float64    `db:"score"`
	Grade               string     `db:"grade"`
	ScoreComponents     []byte     `db:"score_components"`
	Rank                int        `db:"rank"`
	Summary             string     `db:"summary"`
	Recommendation      string     `db:"recommendation"`
	ContextSnapshotJSON []byte     `db:"context_snapshot_json"` // Sprint A: unified BacktestContextSnapshot
	CreatedAt           time.Time  `db:"created_at"`
}

type StrategyExperimentRepository struct {
	db *sqlx.DB
}

func NewStrategyExperimentRepository(db *sqlx.DB) *StrategyExperimentRepository {
	return &StrategyExperimentRepository{db: db}
}

func (r *StrategyExperimentRepository) Create(ctx context.Context, exp *StrategyExperiment) error {
	if exp.ID == uuid.Nil {
		exp.ID = uuid.New()
	}
	if exp.CreatedAt.IsZero() {
		exp.CreatedAt = time.Now().UTC()
	}
	if exp.Status == "" {
		exp.Status = "QUEUED"
	}
	if exp.SearchMethod == "" {
		exp.SearchMethod = "grid"
	}
	if exp.MaxCandidates <= 0 {
		exp.MaxCandidates = 20
	}
	if len(exp.ParameterSpace) == 0 {
		exp.ParameterSpace = []byte(`{}`)
	}
	if exp.RangeDays <= 0 {
		exp.RangeDays = 90
	}
	if exp.InitialCapital <= 0 {
		exp.InitialCapital = 10000
	}
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO strategy_experiments (
			id,user_id,base_template_id,status,parameter_space,search_method,max_candidates,objective,market_regime_ref,
			best_candidate_id,job_id,account_id,symbol,timeframe,initial_capital,range_days,created_at,finished_at
		)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18)
	`, exp.ID, exp.UserID, exp.BaseTemplateID, exp.Status, exp.ParameterSpace, exp.SearchMethod, exp.MaxCandidates, exp.Objective, exp.MarketRegimeRef,
		exp.BestCandidateID, exp.JobID, exp.AccountID, exp.Symbol, exp.Timeframe, exp.InitialCapital, exp.RangeDays, exp.CreatedAt, exp.FinishedAt)
	return err
}

func (r *StrategyExperimentRepository) Get(ctx context.Context, userID, id uuid.UUID) (*StrategyExperiment, error) {
	var exp StrategyExperiment
	err := r.db.GetContext(ctx, &exp, `SELECT * FROM strategy_experiments WHERE id = $1 AND user_id = $2`, id, userID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrStrategyExperimentNotFound
	}
	return &exp, err
}

func (r *StrategyExperimentRepository) List(ctx context.Context, userID uuid.UUID, limit, offset int) ([]StrategyExperiment, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	if offset < 0 {
		offset = 0
	}
	var rows []StrategyExperiment
	err := r.db.SelectContext(ctx, &rows, `SELECT * FROM strategy_experiments WHERE user_id = $1 ORDER BY created_at DESC LIMIT $2 OFFSET $3`, userID, limit, offset)
	return rows, err
}

func (r *StrategyExperimentRepository) Cancel(ctx context.Context, userID, id uuid.UUID) (*StrategyExperiment, error) {
	var exp StrategyExperiment
	err := r.db.GetContext(ctx, &exp, `UPDATE strategy_experiments SET status = 'CANCELLED', finished_at = COALESCE(finished_at, now()) WHERE id = $1 AND user_id = $2 AND status IN ('QUEUED','RUNNING') RETURNING *`, id, userID)
	if errors.Is(err, sql.ErrNoRows) {
		return r.Get(ctx, userID, id)
	}
	return &exp, err
}

func (r *StrategyExperimentRepository) CreateCandidate(ctx context.Context, candidate *StrategyExperimentCandidate) error {
	if candidate.ID == uuid.Nil {
		candidate.ID = uuid.New()
	}
	if candidate.CreatedAt.IsZero() {
		candidate.CreatedAt = time.Now().UTC()
	}
	if len(candidate.Parameters) == 0 {
		candidate.Parameters = []byte(`{}`)
	}
	if len(candidate.ScoreComponents) == 0 {
		candidate.ScoreComponents = []byte(`{}`)
	}
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO strategy_experiment_candidates (id,experiment_id,parameters,draft_code_ref,backtest_run_id,score,grade,score_components,rank,summary,recommendation,context_snapshot_json,created_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13)
	`, candidate.ID, candidate.ExperimentID, candidate.Parameters, candidate.DraftCodeRef, candidate.BacktestRunID, candidate.Score, candidate.Grade, candidate.ScoreComponents, candidate.Rank, candidate.Summary, candidate.Recommendation, candidate.ContextSnapshotJSON, candidate.CreatedAt)
	return err
}

func (r *StrategyExperimentRepository) ListCandidates(ctx context.Context, userID, experimentID uuid.UUID) ([]StrategyExperimentCandidate, error) {
	if _, err := r.Get(ctx, userID, experimentID); err != nil {
		return nil, err
	}
	var rows []StrategyExperimentCandidate
	err := r.db.SelectContext(ctx, &rows, `SELECT * FROM strategy_experiment_candidates WHERE experiment_id = $1 ORDER BY rank ASC, created_at ASC`, experimentID)
	return rows, err
}

func (r *StrategyExperimentRepository) GetCandidate(ctx context.Context, userID, candidateID uuid.UUID) (*StrategyExperimentCandidate, error) {
	var row StrategyExperimentCandidate
	err := r.db.GetContext(ctx, &row, `
		SELECT c.* FROM strategy_experiment_candidates c
		JOIN strategy_experiments e ON e.id = c.experiment_id
		WHERE c.id = $1 AND e.user_id = $2
	`, candidateID, userID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrExperimentCandidateNotFound
	}
	return &row, err
}

// DeleteCandidate deletes a candidate and cascades to the associated backtest run if present.
func (r *StrategyExperimentRepository) DeleteCandidate(ctx context.Context, userID, candidateID uuid.UUID) (bool, error) {
	if r == nil || r.db == nil {
		return false, errors.New("strategy experiment repository not initialized")
	}
	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		return false, err
	}
	defer tx.Rollback()

	var candidate StrategyExperimentCandidate
	err = tx.GetContext(ctx, &candidate, `
		SELECT c.* FROM strategy_experiment_candidates c
		JOIN strategy_experiments e ON e.id = c.experiment_id
		WHERE c.id = $1 AND e.user_id = $2
		FOR UPDATE
	`, candidateID, userID)
	if errors.Is(err, sql.ErrNoRows) {
		return false, ErrExperimentCandidateNotFound
	}
	if err != nil {
		return false, err
	}

	_, err = tx.ExecContext(ctx, `DELETE FROM strategy_experiment_candidates WHERE id = $1`, candidateID)
	if err != nil {
		return false, err
	}

	if candidate.BacktestRunID != nil {
		_, err = tx.ExecContext(ctx, `DELETE FROM backtest_runs WHERE id = $1 AND user_id = $2`, *candidate.BacktestRunID, userID)
		if err != nil {
			return false, err
		}
	}

	if err := tx.Commit(); err != nil {
		return false, err
	}
	return true, nil
}

// DeleteExperiment deletes an experiment, its candidates, and cascades to backtest runs.
func (r *StrategyExperimentRepository) DeleteExperiment(ctx context.Context, userID, experimentID uuid.UUID) (bool, error) {
	if r == nil || r.db == nil {
		return false, errors.New("strategy experiment repository not initialized")
	}
	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		return false, err
	}
	defer tx.Rollback()

	var exp StrategyExperiment
	err = tx.GetContext(ctx, &exp, `SELECT * FROM strategy_experiments WHERE id = $1 AND user_id = $2 FOR UPDATE`, experimentID, userID)
	if errors.Is(err, sql.ErrNoRows) {
		return false, ErrStrategyExperimentNotFound
	}
	if err != nil {
		return false, err
	}

	// Delete backtest runs linked to candidates of this experiment
	_, err = tx.ExecContext(ctx, `
		DELETE FROM backtest_runs
		WHERE id IN (
			SELECT backtest_run_id FROM strategy_experiment_candidates
			WHERE experiment_id = $1 AND backtest_run_id IS NOT NULL
		)
	`, experimentID)
	if err != nil {
		return false, err
	}

	// Delete candidates
	_, err = tx.ExecContext(ctx, `DELETE FROM strategy_experiment_candidates WHERE experiment_id = $1`, experimentID)
	if err != nil {
		return false, err
	}

	// Delete the experiment
	_, err = tx.ExecContext(ctx, `DELETE FROM strategy_experiments WHERE id = $1`, experimentID)
	if err != nil {
		return false, err
	}

	if err := tx.Commit(); err != nil {
		return false, err
	}
	return true, nil
}

func (r *StrategyExperimentRepository) SetBestCandidate(ctx context.Context, experimentID, candidateID uuid.UUID) error {
	_, err := r.db.ExecContext(ctx, `UPDATE strategy_experiments SET best_candidate_id = $2 WHERE id = $1`, experimentID, candidateID)
	return err
}

// ClaimNextQueuedExperiment claims one QUEUED experiment and marks it RUNNING (and starts its job).
func (r *StrategyExperimentRepository) ClaimNextQueuedExperiment(ctx context.Context) (*StrategyExperiment, error) {
	if r == nil || r.db == nil {
		return nil, errors.New("strategy experiment repository not initialized")
	}
	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	var exp StrategyExperiment
	err = tx.GetContext(ctx, &exp, `
		WITH c AS (
			SELECT id FROM strategy_experiments
			WHERE status = 'QUEUED'
			ORDER BY created_at ASC
			LIMIT 1
			FOR UPDATE SKIP LOCKED
		)
		UPDATE strategy_experiments e
		SET status = 'RUNNING'
		FROM c
		WHERE e.id = c.id
		RETURNING e.*
	`)
	if errors.Is(err, sql.ErrNoRows) {
		if cerr := tx.Commit(); cerr != nil {
			return nil, cerr
		}
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if exp.JobID != nil {
		if _, err = tx.ExecContext(ctx, `
			UPDATE jobs SET status = 'running', started_at = COALESCE(started_at, now()),
				stage = 'backtests', progress = 0.02
			WHERE id = $1 AND status IN ('queued','running')
		`, *exp.JobID); err != nil {
			return nil, err
		}
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return &exp, nil
}

func (r *StrategyExperimentRepository) GetStatus(ctx context.Context, experimentID uuid.UUID) (string, error) {
	var s string
	err := r.db.GetContext(ctx, &s, `SELECT status FROM strategy_experiments WHERE id = $1`, experimentID)
	return s, err
}

func (r *StrategyExperimentRepository) FinalizeSuccess(ctx context.Context, experimentID uuid.UUID, best *uuid.UUID, fin time.Time) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE strategy_experiments
		SET status = 'SUCCEEDED', finished_at = $2, best_candidate_id = COALESCE($3, best_candidate_id)
		WHERE id = $1
	`, experimentID, fin, best)
	return err
}

func (r *StrategyExperimentRepository) FinalizeFailed(ctx context.Context, experimentID uuid.UUID, fin time.Time) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE strategy_experiments SET status = 'FAILED', finished_at = $2 WHERE id = $1
	`, experimentID, fin)
	return err
}

// UpdateDetectedRegimeSnapshot persists JSON from auto-detect (QuantDinger-style experiment context).
func (r *StrategyExperimentRepository) UpdateDetectedRegimeSnapshot(ctx context.Context, experimentID uuid.UUID, snapshotJSON string) error {
	if r == nil || r.db == nil {
		return errors.New("strategy experiment repository not initialized")
	}
	_, err := r.db.ExecContext(ctx, `
		UPDATE strategy_experiments SET detected_regime_snapshot = $2 WHERE id = $1
	`, experimentID, snapshotJSON)
	return err
}
