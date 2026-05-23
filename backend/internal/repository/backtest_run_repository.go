package repository

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	"github.com/lib/pq"
)

type BacktestRunRepository struct {
	db *sqlx.DB
}

type BacktestRun struct {
	ID                       uuid.UUID      `db:"id"`
	UserID                   uuid.UUID      `db:"user_id"`
	AccountID                uuid.UUID      `db:"account_id"`
	Symbol                   string         `db:"symbol"`
	Timeframe                string         `db:"timeframe"`
	DatasetID                *uuid.UUID     `db:"dataset_id"`
	TemplateID               *uuid.UUID     `db:"template_id"`
	TemplateDraftID          *uuid.UUID     `db:"template_draft_id"`
	Mode                     string         `db:"mode"`
	FromTs                   *time.Time     `db:"from_ts"`
	ToTs                     *time.Time     `db:"to_ts"`
	CancelRequestedAt        *time.Time     `db:"cancel_requested_at"`
	LeaseUntil               *time.Time     `db:"lease_until"`
	StrategyCodeHash         string         `db:"strategy_code_hash"`
	PythonServiceVersion     *string        `db:"python_service_version"`
	CostModelSnapshot        []byte         `db:"cost_model_snapshot"`
	Metrics                  []byte         `db:"metrics"`
	EquityCurve              []byte         `db:"equity_curve"`
	Status                   string         `db:"status"`
	Error                    string         `db:"error"`
	StartedAt                *time.Time     `db:"started_at"`
	FinishedAt               *time.Time     `db:"finished_at"`
	StrategyCode             *string        `db:"strategy_code"`
	InitialCapital           *float64       `db:"initial_capital"`
	ExtraSymbols             pq.StringArray `db:"extra_symbols"`
	OOSSplitRatio            float64        `db:"oos_split_ratio"` // Sprint B: IS/OOS 分割比例
	RegimeAnalysis           []byte         `db:"regime_analysis"`
	SplitMetricsJSON         []byte         `db:"split_metrics_json"` // Sprint B: IS/OOS 分割指标
	CreatedAt                time.Time      `db:"created_at"`
	EngineVersion            *string        `db:"engine_version"`
	StrategyMetadataJSON     []byte         `db:"strategy_metadata_json"`
	ParameterSnapshotJSON    []byte         `db:"parameter_snapshot_json"`
	MarketWindowSnapshotJSON []byte         `db:"market_window_snapshot_json"`
	RiskAssessmentJSON       []byte         `db:"risk_assessment_json"`
	ReproducibilityKey       *string        `db:"reproducibility_key"`
	FailureCategory          *string        `db:"failure_category"`
}

// BacktestRunExplainExt optional P2/P2.5 columns for UpdateAsyncFields; empty slices / nil pointers mean no change.
type BacktestRunExplainExt struct {
	CostModelSnapshot        []byte
	EngineVersion            *string
	StrategyMetadataJSON     []byte
	ParameterSnapshotJSON    []byte
	MarketWindowSnapshotJSON []byte
	RiskAssessmentJSON       []byte
	ReproducibilityKey       *string
	FailureCategory          *string
	SplitMetricsJSON         []byte // Sprint B: IS/OOS 分割指标 JSON
}

func NewBacktestRunRepository(db *sqlx.DB) *BacktestRunRepository {
	return &BacktestRunRepository{db: db}
}

func (r *BacktestRunRepository) Create(ctx context.Context, run *BacktestRun) (uuid.UUID, error) {
	query := `
		INSERT INTO backtest_runs (
			id, user_id, account_id, symbol, timeframe, dataset_id, template_id, template_draft_id,
			mode, from_ts, to_ts,
			cancel_requested_at, lease_until,
			strategy_code_hash, python_service_version,
			cost_model_snapshot, metrics, equity_curve,
			status, error, started_at, finished_at, strategy_code, initial_capital,
			extra_symbols, regime_analysis,
			oos_split_ratio, created_at
		)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18,$19,$20,$21,$22,$23,$24,$25,$26,$27,CURRENT_TIMESTAMP)
		RETURNING id
	`
	id := run.ID
	if id == uuid.Nil {
		id = uuid.New()
	}
	var out uuid.UUID
	err := r.db.QueryRowxContext(ctx, query,
		id,
		run.UserID,
		run.AccountID,
		run.Symbol,
		run.Timeframe,
		run.DatasetID,
		run.TemplateID,
		run.TemplateDraftID,
		run.Mode,
		run.FromTs,
		run.ToTs,
		run.CancelRequestedAt,
		run.LeaseUntil,
		run.StrategyCodeHash,
		run.PythonServiceVersion,
		run.CostModelSnapshot,
		run.Metrics,
		run.EquityCurve,
		run.Status,
		run.Error,
		run.StartedAt,
		run.FinishedAt,
		run.StrategyCode,
		run.InitialCapital,
		run.ExtraSymbols,
		run.RegimeAnalysis,
		run.OOSSplitRatio,
	).Scan(&out)
	return out, err
}

func (r *BacktestRunRepository) GetByID(ctx context.Context, userID, runID uuid.UUID) (*BacktestRun, error) {
	if r == nil || r.db == nil {
		return nil, errors.New("repository not initialized")
	}
	var out BacktestRun
	query := `
		SELECT
			id, user_id, account_id, symbol, timeframe, dataset_id, template_id, template_draft_id,
			mode, from_ts, to_ts,
			cancel_requested_at, lease_until,
			strategy_code_hash, python_service_version,
			cost_model_snapshot, metrics, equity_curve,
			status, error, started_at, finished_at, strategy_code, initial_capital,
			extra_symbols, regime_analysis,
			engine_version, strategy_metadata_json, parameter_snapshot_json, market_window_snapshot_json,
			risk_assessment_json, reproducibility_key, failure_category,
			created_at
		FROM backtest_runs
		WHERE id = $1 AND user_id = $2
	`
	err := r.db.GetContext(ctx, &out, query, runID, userID)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

func (r *BacktestRunRepository) ListByUser(ctx context.Context, userID uuid.UUID, accountID *uuid.UUID, limit, offset int) ([]*BacktestRun, error) {
	if r == nil || r.db == nil {
		return nil, errors.New("repository not initialized")
	}
	if limit <= 0 {
		limit = 50
	}
	if limit > 200 {
		limit = 200
	}
	if offset < 0 {
		offset = 0
	}

	items := []*BacktestRun{}
	if accountID == nil || *accountID == uuid.Nil {
		query := `
			SELECT
				id, user_id, account_id, symbol, timeframe, dataset_id, template_id, template_draft_id,
				mode, from_ts, to_ts,
				cancel_requested_at, lease_until,
				strategy_code_hash, python_service_version,
				cost_model_snapshot, metrics, equity_curve,
				status, error, started_at, finished_at, strategy_code, initial_capital,
				extra_symbols, regime_analysis,
				engine_version, strategy_metadata_json, parameter_snapshot_json, market_window_snapshot_json,
				risk_assessment_json, reproducibility_key, failure_category,
				created_at
			FROM backtest_runs
			WHERE user_id = $1
			ORDER BY created_at DESC
			LIMIT $2 OFFSET $3
		`
		err := r.db.SelectContext(ctx, &items, query, userID, limit, offset)
		return items, err
	}

	query := `
		SELECT
			id, user_id, account_id, symbol, timeframe, dataset_id, template_id, template_draft_id,
			mode, from_ts, to_ts,
			cancel_requested_at, lease_until,
			strategy_code_hash, python_service_version,
			cost_model_snapshot, metrics, equity_curve,
			status, error, started_at, finished_at, strategy_code, initial_capital,
			extra_symbols, regime_analysis,
			engine_version, strategy_metadata_json, parameter_snapshot_json, market_window_snapshot_json,
			risk_assessment_json, reproducibility_key, failure_category,
			created_at
		FROM backtest_runs
		WHERE user_id = $1 AND account_id = $2
		ORDER BY created_at DESC
		LIMIT $3 OFFSET $4
	`
	err := r.db.SelectContext(ctx, &items, query, userID, *accountID, limit, offset)
	return items, err
}

func (r *BacktestRunRepository) ClaimNextForWork(ctx context.Context, leaseUntil time.Time) (*BacktestRun, error) {
	if r == nil || r.db == nil {
		return nil, errors.New("repository not initialized")
	}
	var out BacktestRun
	// Claim a single run that is pending or a stale running lease.
	// Also claim cancel-requested runs so the worker can finalize cancellation.
	query := `
		WITH candidate AS (
			SELECT b.id
			FROM backtest_runs b
			WHERE
				(status = 'PENDING')
				OR (status = 'CANCEL_REQUESTED' AND finished_at IS NULL)
				OR (
					status = 'RUNNING'
					AND finished_at IS NULL
					AND lease_until IS NOT NULL
					AND lease_until < CURRENT_TIMESTAMP
				)
			ORDER BY (status = 'CANCEL_REQUESTED') DESC, created_at ASC
			LIMIT 1
			FOR UPDATE SKIP LOCKED
		)
		UPDATE backtest_runs b
		SET
			status = 'RUNNING',
			started_at = COALESCE(b.started_at, CURRENT_TIMESTAMP),
			lease_until = $1
		FROM candidate c
		WHERE b.id = c.id
		RETURNING
			b.id, b.user_id, b.account_id, b.symbol, b.timeframe, b.dataset_id, b.template_id, b.template_draft_id,
			b.mode, b.from_ts, b.to_ts,
			b.cancel_requested_at, b.lease_until,
			b.strategy_code_hash, b.python_service_version,
			b.cost_model_snapshot, b.metrics, b.equity_curve,
			b.status, b.error, b.started_at, b.finished_at, b.strategy_code, b.initial_capital,
			b.extra_symbols, b.regime_analysis,
			b.engine_version, b.strategy_metadata_json, b.parameter_snapshot_json, b.market_window_snapshot_json,
			b.risk_assessment_json, b.reproducibility_key, b.failure_category,
			b.created_at
	`
	err := r.db.GetContext(ctx, &out, query, leaseUntil)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

func (r *BacktestRunRepository) ExtendLease(ctx context.Context, userID, runID uuid.UUID, leaseUntil time.Time) error {
	if r == nil || r.db == nil {
		return errors.New("repository not initialized")
	}
	query := `
		UPDATE backtest_runs
		SET lease_until = $3
		WHERE id = $1 AND user_id = $2 AND finished_at IS NULL
	`
	_, err := r.db.ExecContext(ctx, query, runID, userID, leaseUntil)
	return err
}

func (r *BacktestRunRepository) RequestCancel(ctx context.Context, userID, runID uuid.UUID) error {
	if r == nil || r.db == nil {
		return errors.New("repository not initialized")
	}
	query := `
		UPDATE backtest_runs
		SET
			status = CASE
				WHEN status IN ('SUCCEEDED','FAILED','CANCELED') THEN status
				ELSE 'CANCEL_REQUESTED'
			END,
			cancel_requested_at = COALESCE(cancel_requested_at, CURRENT_TIMESTAMP)
		WHERE id = $1 AND user_id = $2
	`
	_, err := r.db.ExecContext(ctx, query, runID, userID)
	return err
}

func (r *BacktestRunRepository) Delete(ctx context.Context, userID, runID uuid.UUID) (bool, error) {
	if r == nil || r.db == nil {
		return false, errors.New("repository not initialized")
	}
	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		return false, err
	}
	defer tx.Rollback()

	res, err := tx.ExecContext(ctx, `
		DELETE FROM backtest_runs
		WHERE id = $1 AND user_id = $2
	`, runID, userID)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return false, err
	}
	if n == 0 {
		return false, nil
	}

	// Clear backtest_run_id on candidate references so they don't reappear on refresh.
	_, err = tx.ExecContext(ctx, `
		UPDATE strategy_experiment_candidates
		SET backtest_run_id = NULL
		WHERE backtest_run_id = $1
	`, runID)
	if err != nil {
		return false, err
	}

	if err := tx.Commit(); err != nil {
		return false, err
	}
	return true, nil
}

func (r *BacktestRunRepository) CountActiveByUser(ctx context.Context, userID uuid.UUID) (int, error) {
	if r == nil || r.db == nil {
		return 0, errors.New("repository not initialized")
	}
	var n int
	query := `
		SELECT COUNT(1)
		FROM backtest_runs
		WHERE user_id = $1 AND status IN ('PENDING','RUNNING','CANCEL_REQUESTED')
	`
	err := r.db.GetContext(ctx, &n, query, userID)
	return n, err
}

func (r *BacktestRunRepository) CountPendingByUser(ctx context.Context, userID uuid.UUID) (int, error) {
	if r == nil || r.db == nil {
		return 0, errors.New("repository not initialized")
	}
	var n int
	query := `
		SELECT COUNT(1)
		FROM backtest_runs
		WHERE user_id = $1 AND status = 'PENDING'
	`
	err := r.db.GetContext(ctx, &n, query, userID)
	return n, err
}

func (r *BacktestRunRepository) CountRecentStartsByUser(ctx context.Context, userID uuid.UUID, since time.Time) (int, error) {
	if r == nil || r.db == nil {
		return 0, errors.New("repository not initialized")
	}
	var n int
	query := `
		SELECT COUNT(1)
		FROM backtest_runs
		WHERE user_id = $1 AND created_at >= $2
	`
	err := r.db.GetContext(ctx, &n, query, userID, since)
	return n, err
}

func (r *BacktestRunRepository) CountActiveByAccount(ctx context.Context, userID, accountID uuid.UUID) (int, error) {
	if r == nil || r.db == nil {
		return 0, errors.New("repository not initialized")
	}
	var n int
	query := `
		SELECT COUNT(1)
		FROM backtest_runs
		WHERE user_id = $1 AND account_id = $2 AND status IN ('PENDING','RUNNING','CANCEL_REQUESTED')
	`
	err := r.db.GetContext(ctx, &n, query, userID, accountID)
	return n, err
}

func (r *BacktestRunRepository) CountPendingByAccount(ctx context.Context, userID, accountID uuid.UUID) (int, error) {
	if r == nil || r.db == nil {
		return 0, errors.New("repository not initialized")
	}
	var n int
	query := `
		SELECT COUNT(1)
		FROM backtest_runs
		WHERE user_id = $1 AND account_id = $2 AND status = 'PENDING'
	`
	err := r.db.GetContext(ctx, &n, query, userID, accountID)
	return n, err
}

func (r *BacktestRunRepository) GetStatusAndCancelRequestedAt(ctx context.Context, userID, runID uuid.UUID) (string, *time.Time, error) {
	if r == nil || r.db == nil {
		return "", nil, errors.New("repository not initialized")
	}
	var status string
	var cancelAt *time.Time
	query := `
		SELECT status, cancel_requested_at
		FROM backtest_runs
		WHERE id = $1 AND user_id = $2
	`
	err := r.db.QueryRowxContext(ctx, query, runID, userID).Scan(&status, &cancelAt)
	return status, cancelAt, err
}

func (r *BacktestRunRepository) UpdateAsyncFields(ctx context.Context, userID, runID uuid.UUID, status string, errMsg string, startedAt, finishedAt *time.Time, metrics, equityCurve []byte, ext *BacktestRunExplainExt) error {
	if r == nil || r.db == nil {
		return errors.New("repository not initialized")
	}
	if ext == nil {
		ext = &BacktestRunExplainExt{}
	}
	var (
		costSnap   interface{}
		engVer     interface{}
		strMeta    interface{}
		paramSnap  interface{}
		marketSnap interface{}
		riskSnap   interface{}
		reproKey   interface{}
		failCat    interface{}
	)
	if len(ext.CostModelSnapshot) > 0 {
		costSnap = ext.CostModelSnapshot
	}
	if ext.EngineVersion != nil && *ext.EngineVersion != "" {
		engVer = *ext.EngineVersion
	}
	if len(ext.StrategyMetadataJSON) > 0 {
		strMeta = ext.StrategyMetadataJSON
	}
	if len(ext.ParameterSnapshotJSON) > 0 {
		paramSnap = ext.ParameterSnapshotJSON
	}
	if len(ext.MarketWindowSnapshotJSON) > 0 {
		marketSnap = ext.MarketWindowSnapshotJSON
	}
	if len(ext.RiskAssessmentJSON) > 0 {
		riskSnap = ext.RiskAssessmentJSON
	}
	if ext.ReproducibilityKey != nil && *ext.ReproducibilityKey != "" {
		reproKey = *ext.ReproducibilityKey
	}
	if ext.FailureCategory != nil && *ext.FailureCategory != "" {
		failCat = *ext.FailureCategory
	}
	splitJSON := interface{}(nil)
	if len(ext.SplitMetricsJSON) > 0 {
		splitJSON = ext.SplitMetricsJSON
	}
	query := `
		UPDATE backtest_runs
		SET
			status = COALESCE(NULLIF($3, ''), status),
			error = $4,
			started_at = COALESCE($5, started_at),
			finished_at = COALESCE($6, finished_at),
			lease_until = CASE
				WHEN COALESCE(NULLIF($3, ''), status) IN ('SUCCEEDED','FAILED','CANCELED') THEN NULL
				ELSE lease_until
			END,
			metrics = COALESCE($7, metrics),
			equity_curve = COALESCE($8, equity_curve),
			cost_model_snapshot = COALESCE($9::jsonb, cost_model_snapshot),
			engine_version = COALESCE($10, engine_version),
			strategy_metadata_json = COALESCE($11::jsonb, strategy_metadata_json),
			parameter_snapshot_json = COALESCE($12::jsonb, parameter_snapshot_json),
			market_window_snapshot_json = COALESCE($13::jsonb, market_window_snapshot_json),
			risk_assessment_json = COALESCE($14::jsonb, risk_assessment_json),
			reproducibility_key = COALESCE($15, reproducibility_key),
			failure_category = COALESCE($16, failure_category),
			split_metrics_json = COALESCE($17::jsonb, split_metrics_json)
		WHERE id = $1 AND user_id = $2
	`
	_, err := r.db.ExecContext(ctx, query, runID, userID, status, errMsg, startedAt, finishedAt, metrics, equityCurve,
		costSnap, engVer, strMeta, paramSnap, marketSnap, riskSnap, reproKey, failCat, splitJSON)
	return err
}

func (r *BacktestRunRepository) UpdateRegimeAnalysis(ctx context.Context, userID, runID uuid.UUID, regimeAnalysis []byte) error {
	if r == nil || r.db == nil {
		return errors.New("repository not initialized")
	}
	_, err := r.db.ExecContext(ctx, `
		UPDATE backtest_runs SET regime_analysis = $1 WHERE id = $2 AND user_id = $3
	`, regimeAnalysis, runID, userID)
	return err
}
