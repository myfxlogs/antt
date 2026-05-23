package research

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
)

// ExperimentRun is the repository model for research_experiment_run table.
type ExperimentRun struct {
	ID           uuid.UUID       `db:"id"`
	ExperimentID string          `db:"experiment_id"`
	TaskID       *string         `db:"task_id"`
	ParamsJSON   json.RawMessage `db:"params_json"`
	MetricsJSON  json.RawMessage `db:"metrics_json"`
	DataHash     *string         `db:"data_hash"`
	ImageDigest  *string         `db:"image_digest"`
	GitCommit    *string         `db:"git_commit"`
	OwnerID      uuid.UUID       `db:"owner_id"`
	CreatedAt    time.Time       `db:"created_at"`
}

// ExperimentRunRepository manages research_experiment_run persistence.
type ExperimentRunRepository struct {
	db *sqlx.DB
}

func NewExperimentRunRepository(db *sqlx.DB) *ExperimentRunRepository {
	return &ExperimentRunRepository{db: db}
}

func (r *ExperimentRunRepository) Create(ctx context.Context, er *ExperimentRun) (uuid.UUID, error) {
	query := `
		INSERT INTO research_experiment_run (
			id, experiment_id, task_id, params_json, metrics_json,
			data_hash, image_digest, git_commit, owner_id
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9) RETURNING id
	`
	if er.ID == uuid.Nil {
		er.ID = uuid.New()
	}
	var out uuid.UUID
	err := r.db.QueryRowxContext(ctx, query,
		er.ID, er.ExperimentID, er.TaskID, er.ParamsJSON, er.MetricsJSON,
		er.DataHash, er.ImageDigest, er.GitCommit, er.OwnerID,
	).Scan(&out)
	return out, err
}

func (r *ExperimentRunRepository) GetByID(ctx context.Context, id uuid.UUID) (*ExperimentRun, error) {
	query := `SELECT * FROM research_experiment_run WHERE id = $1`
	var er ExperimentRun
	if err := r.db.GetContext(ctx, &er, query, id); err != nil {
		return nil, err
	}
	return &er, nil
}

func (r *ExperimentRunRepository) List(ctx context.Context, experimentID string, limit, offset int) ([]*ExperimentRun, error) {
	query := `SELECT * FROM research_experiment_run WHERE experiment_id = $1 ORDER BY created_at DESC`
	args := []interface{}{experimentID}
	idx := 2
	if limit <= 0 {
		limit = 50
	}
	if limit > 200 {
		limit = 200
	}
	if offset < 0 {
		offset = 0
	}
	query += " LIMIT $" + itoa(idx)
	args = append(args, limit)
	idx++
	query += " OFFSET $" + itoa(idx)
	args = append(args, offset)

	var rows []*ExperimentRun
	if err := r.db.SelectContext(ctx, &rows, query, args...); err != nil {
		return nil, err
	}
	return rows, nil
}

func (r *ExperimentRunRepository) UpdateMetrics(ctx context.Context, id uuid.UUID, metrics json.RawMessage) error {
	query := `UPDATE research_experiment_run SET metrics_json=$2 WHERE id=$1`
	_, err := r.db.ExecContext(ctx, query, id, metrics)
	return err
}
