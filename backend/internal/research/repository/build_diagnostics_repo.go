package research

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
)

// ── Build diagnostics repository (per 数据集借鉴优化.md §13) ──

// BuildDiagnostics is the repository model for research_dataset_build_diagnostics.
type BuildDiagnostics struct {
	ID              uuid.UUID       `db:"id"`
	UserID          uuid.UUID       `db:"user_id"`
	AccountID       uuid.UUID       `db:"account_id"`
	DatasetID       uuid.UUID       `db:"dataset_id"`
	Symbol          string          `db:"symbol"`
	Timeframe       string          `db:"timeframe"`
	RequestedFrom   time.Time       `db:"requested_from"`
	RequestedTo     time.Time       `db:"requested_to"`
	SourcePath      string          `db:"source_path"`
	DBRows          int             `db:"db_rows"`
	RemoteAttempted bool            `db:"remote_attempted"`
	RemoteRows      int             `db:"remote_rows"`
	Status          string          `db:"status"`
	ErrorCode       string          `db:"error_code"`
	ErrorMessage    string          `db:"error_message"`
	DiagnosticsJSON json.RawMessage `db:"diagnostics_json"`
	CreatedAt       time.Time       `db:"created_at"`
}

// BuildDiagnosticsRepository manages build diagnostics persistence.
type BuildDiagnosticsRepository struct {
	db *sqlx.DB
}

// NewBuildDiagnosticsRepository creates a new repository.
func NewBuildDiagnosticsRepository(db *sqlx.DB) *BuildDiagnosticsRepository {
	return &BuildDiagnosticsRepository{db: db}
}

// Create inserts a new build diagnostics record.
func (r *BuildDiagnosticsRepository) Create(ctx context.Context, d *BuildDiagnostics) error {
	if d.ID == uuid.Nil {
		d.ID = uuid.New()
	}
	query := `
		INSERT INTO research_dataset_build_diagnostics (
			id, user_id, account_id, dataset_id, symbol, timeframe,
			requested_from, requested_to, source_path,
			db_rows, remote_attempted, remote_rows,
			status, error_code, error_message, diagnostics_json
		) VALUES (
			$1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16
		)`
	_, err := r.db.ExecContext(ctx, query,
		d.ID, d.UserID, d.AccountID, d.DatasetID,
		d.Symbol, d.Timeframe,
		d.RequestedFrom, d.RequestedTo, d.SourcePath,
		d.DBRows, d.RemoteAttempted, d.RemoteRows,
		d.Status, d.ErrorCode, d.ErrorMessage, d.DiagnosticsJSON,
	)
	return err
}

// GetByDatasetID retrieves diagnostics for a dataset.
func (r *BuildDiagnosticsRepository) GetByDatasetID(ctx context.Context, datasetID uuid.UUID) (*BuildDiagnostics, error) {
	query := `SELECT * FROM research_dataset_build_diagnostics WHERE dataset_id = $1 ORDER BY created_at DESC LIMIT 1`
	var d BuildDiagnostics
	if err := r.db.GetContext(ctx, &d, query, datasetID); err != nil {
		return nil, err
	}
	return &d, nil
}
