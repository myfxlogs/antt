package research

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
)

// ResearchModel is the repository model for research_model table.
type ResearchModel struct {
	ModelID    string          `db:"model_id"`
	Version    string          `db:"version"`
	Type       string          `db:"type"`
	FeatureSet json.RawMessage `db:"feature_set"`
	Artifact   json.RawMessage `db:"artifact"`
	BlobURI    *string         `db:"blob_uri"`
	Status     string          `db:"status"`
	OwnerID    uuid.UUID       `db:"owner_id"`
	CreatedAt  time.Time       `db:"created_at"`
	UpdatedAt  time.Time       `db:"updated_at"`
}

// ResearchModelTrain is the repository model for research_model_train table.
type ResearchModelTrain struct {
	ID           uuid.UUID       `db:"id"`
	ModelID      string          `db:"model_id"`
	HypothesisID *string         `db:"hypothesis_id"`
	DatasetID    uuid.UUID       `db:"dataset_id"`
	TaskID       *string         `db:"task_id"`
	Artifact     json.RawMessage `db:"artifact"`
	Metrics      json.RawMessage `db:"metrics"`
	Verdict      string          `db:"verdict"`
	CreatedAt    time.Time       `db:"created_at"`
}

// ResearchModelRepository manages research_model and research_model_train persistence.
type ResearchModelRepository struct {
	db *sqlx.DB
}

func NewResearchModelRepository(db *sqlx.DB) *ResearchModelRepository {
	return &ResearchModelRepository{db: db}
}

// ── Model methods ──

func (r *ResearchModelRepository) Create(ctx context.Context, m *ResearchModel) error {
	query := `
		INSERT INTO research_model (model_id, version, type, feature_set, artifact, blob_uri, status, owner_id)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8)
		ON CONFLICT (model_id) DO NOTHING
	`
	_, err := r.db.ExecContext(ctx, query,
		m.ModelID, m.Version, m.Type, m.FeatureSet, m.Artifact, m.BlobURI, m.Status, m.OwnerID,
	)
	return err
}

func (r *ResearchModelRepository) GetByID(ctx context.Context, modelID string) (*ResearchModel, error) {
	query := `SELECT * FROM research_model WHERE model_id = $1`
	var m ResearchModel
	if err := r.db.GetContext(ctx, &m, query, modelID); err != nil {
		return nil, err
	}
	return &m, nil
}

func (r *ResearchModelRepository) List(ctx context.Context, status string, limit, offset int) ([]*ResearchModel, error) {
	query := `SELECT * FROM research_model WHERE 1=1`
	args := []interface{}{}
	idx := 1
	if status != "" {
		query += " AND status = $" + itoa(idx)
		args = append(args, status)
		idx++
	}
	query += " ORDER BY updated_at DESC"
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

	var rows []*ResearchModel
	if err := r.db.SelectContext(ctx, &rows, query, args...); err != nil {
		return nil, err
	}
	return rows, nil
}

func (r *ResearchModelRepository) UpdateStatus(ctx context.Context, modelID, status string) error {
	query := `UPDATE research_model SET status=$2, updated_at=CURRENT_TIMESTAMP WHERE model_id=$1`
	_, err := r.db.ExecContext(ctx, query, modelID, status)
	return err
}

func (r *ResearchModelRepository) UpdateArtifact(ctx context.Context, modelID string, artifact json.RawMessage) error {
	query := `UPDATE research_model SET artifact=$2, updated_at=CURRENT_TIMESTAMP WHERE model_id=$1`
	_, err := r.db.ExecContext(ctx, query, modelID, artifact)
	return err
}

// ── Train methods ──

func (r *ResearchModelRepository) CreateTrain(ctx context.Context, mt *ResearchModelTrain) (uuid.UUID, error) {
	query := `
		INSERT INTO research_model_train (id, model_id, hypothesis_id, dataset_id, task_id, artifact, metrics, verdict)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8) RETURNING id
	`
	if mt.ID == uuid.Nil {
		mt.ID = uuid.New()
	}
	var out uuid.UUID
	err := r.db.QueryRowxContext(ctx, query,
		mt.ID, mt.ModelID, mt.HypothesisID, mt.DatasetID, mt.TaskID, mt.Artifact, mt.Metrics, mt.Verdict,
	).Scan(&out)
	return out, err
}

func (r *ResearchModelRepository) GetTrainByID(ctx context.Context, id uuid.UUID) (*ResearchModelTrain, error) {
	query := `SELECT * FROM research_model_train WHERE id = $1`
	var mt ResearchModelTrain
	if err := r.db.GetContext(ctx, &mt, query, id); err != nil {
		return nil, err
	}
	return &mt, nil
}

func (r *ResearchModelRepository) ListTrainsByModelID(ctx context.Context, modelID string, limit int) ([]*ResearchModelTrain, error) {
	query := `SELECT * FROM research_model_train WHERE model_id = $1 ORDER BY created_at DESC`
	args := []interface{}{modelID}
	if limit <= 0 {
		limit = 20
	}
	query += " LIMIT $" + itoa(2)
	args = append(args, limit)

	var rows []*ResearchModelTrain
	if err := r.db.SelectContext(ctx, &rows, query, args...); err != nil {
		return nil, err
	}
	return rows, nil
}
