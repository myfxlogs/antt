package research

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	"github.com/lib/pq"
)

// ResearchFactor is the repository model for research_factor table.
type ResearchFactor struct {
	FactorID         string          `db:"factor_id"`
	Kind             string          `db:"kind"`
	Category         string          `db:"category"`
	Spec             json.RawMessage `db:"spec"`
	Status           string          `db:"status"`
	OwnerID          uuid.UUID       `db:"owner_id"`
	DisplayName      string          `db:"display_name"`
	Formula          string          `db:"formula"`
	Horizon          string          `db:"horizon"`
	ParamsJSON       json.RawMessage `db:"params_json"`
	Standardize      string          `db:"standardize"`
	Neutralization   []string        `db:"neutralization"`
	Winsorize        []float64       `db:"winsorize"`
	RequiresKind     string          `db:"requires_kind"`
	Rationale        string          `db:"rationale"`
	Source           string          `db:"source"`
	AIAssisted       bool            `db:"ai_assisted"`
	AssistantTraceID string          `db:"assistant_trace_id"`
	SchemaVersion    string          `db:"schema_version"`
	CreatedAt        time.Time       `db:"created_at"`
	UpdatedAt        time.Time       `db:"updated_at"`
}

// ResearchFactorTest is the repository model for research_factor_test table.
type ResearchFactorTest struct {
	ID           uuid.UUID       `db:"id"`
	FactorID     string          `db:"factor_id"`
	HypothesisID *string         `db:"hypothesis_id"`
	DatasetID    uuid.UUID       `db:"dataset_id"`
	TaskID       *string         `db:"task_id"`
	Metrics      json.RawMessage `db:"metrics"`
	Verdict      string          `db:"verdict"`
	CreatedAt    time.Time       `db:"created_at"`
}

// ResearchFactorRepository manages research_factor persistence.
type ResearchFactorRepository struct {
	db *sqlx.DB
}

func NewResearchFactorRepository(db *sqlx.DB) *ResearchFactorRepository {
	return &ResearchFactorRepository{db: db}
}

func (r *ResearchFactorRepository) Create(ctx context.Context, f *ResearchFactor) error {
	query := `
		INSERT INTO research_factor (
			factor_id, kind, category, spec, status, owner_id,
			display_name, formula, horizon, params_json,
			standardize, neutralization, winsorize, requires_kind, rationale,
			source, ai_assisted, assistant_trace_id, schema_version
		) VALUES (
			$1,$2,$3,$4,$5,$6,
			$7,$8,$9,$10,
			$11,$12,$13,$14,$15,
			$16,$17,$18,'2.0'
		)
		ON CONFLICT (factor_id) DO NOTHING
	`
	_, err := r.db.ExecContext(ctx, query,
		f.FactorID, f.Kind, f.Category, f.Spec, f.Status, f.OwnerID,
		f.DisplayName, f.Formula, f.Horizon, f.ParamsJSON,
		f.Standardize, pq.Array(f.Neutralization), pq.Array(f.Winsorize), f.RequiresKind, f.Rationale,
		f.Source, f.AIAssisted, f.AssistantTraceID,
	)
	return err
}

func (r *ResearchFactorRepository) GetByID(ctx context.Context, factorID string) (*ResearchFactor, error) {
	query := `SELECT * FROM research_factor WHERE factor_id = $1`
	var f ResearchFactor
	if err := r.db.GetContext(ctx, &f, query, factorID); err != nil {
		return nil, err
	}
	return &f, nil
}

func (r *ResearchFactorRepository) List(
	ctx context.Context, kind, status, source, category string, limit, offset int,
) ([]*ResearchFactor, error) {
	query := `SELECT * FROM research_factor WHERE 1=1`
	args := []interface{}{}
	idx := 1
	if kind != "" {
		query += " AND kind = $" + itoa(idx)
		args = append(args, kind)
		idx++
	}
	if status != "" {
		query += " AND status = $" + itoa(idx)
		args = append(args, status)
		idx++
	}
	if source != "" {
		query += " AND source = $" + itoa(idx)
		args = append(args, source)
		idx++
	}
	if category != "" {
		query += " AND category = $" + itoa(idx)
		args = append(args, category)
		idx++
	}
	query += " ORDER BY created_at DESC"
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

	var rows []*ResearchFactor
	if err := r.db.SelectContext(ctx, &rows, query, args...); err != nil {
		return nil, err
	}
	return rows, nil
}

func (r *ResearchFactorRepository) ListByIDs(ctx context.Context, factorIDs []string) ([]*ResearchFactor, error) {
	query := `SELECT * FROM research_factor WHERE factor_id = ANY($1) ORDER BY created_at DESC`
	var rows []*ResearchFactor
	if err := r.db.SelectContext(ctx, &rows, query, pq.Array(factorIDs)); err != nil {
		return nil, err
	}
	return rows, nil
}

func (r *ResearchFactorRepository) UpdateStatus(ctx context.Context, factorID, status string) error {
	query := `UPDATE research_factor SET status=$2, updated_at=CURRENT_TIMESTAMP WHERE factor_id=$1`
	_, err := r.db.ExecContext(ctx, query, factorID, status)
	return err
}

func (r *ResearchFactorRepository) UpdateSpec(ctx context.Context, factorID string, spec json.RawMessage) error {
	query := `UPDATE research_factor SET spec=$2, updated_at=CURRENT_TIMESTAMP WHERE factor_id=$1`
	_, err := r.db.ExecContext(ctx, query, factorID, spec)
	return err
}

// ── FactorTest methods ──

func (r *ResearchFactorRepository) CreateTest(ctx context.Context, ft *ResearchFactorTest) (uuid.UUID, error) {
	query := `
		INSERT INTO research_factor_test (id, factor_id, hypothesis_id, dataset_id, task_id, metrics, verdict)
		VALUES ($1,$2,$3,$4,$5,$6,$7) RETURNING id
	`
	if ft.ID == uuid.Nil {
		ft.ID = uuid.New()
	}
	var out uuid.UUID
	err := r.db.QueryRowxContext(ctx, query,
		ft.ID, ft.FactorID, ft.HypothesisID, ft.DatasetID, ft.TaskID, ft.Metrics, ft.Verdict,
	).Scan(&out)
	return out, err
}

func (r *ResearchFactorRepository) GetTestByID(ctx context.Context, id uuid.UUID) (*ResearchFactorTest, error) {
	query := `SELECT * FROM research_factor_test WHERE id = $1`
	var ft ResearchFactorTest
	if err := r.db.GetContext(ctx, &ft, query, id); err != nil {
		return nil, err
	}
	return &ft, nil
}

func (r *ResearchFactorRepository) ListTestsByFactorID(ctx context.Context, factorID string, limit int) ([]*ResearchFactorTest, error) {
	query := `SELECT * FROM research_factor_test WHERE factor_id = $1 ORDER BY created_at DESC`
	args := []interface{}{factorID}
	if limit <= 0 {
		limit = 20
	}
	query += " LIMIT $" + itoa(2)
	args = append(args, limit)

	var rows []*ResearchFactorTest
	if err := r.db.SelectContext(ctx, &rows, query, args...); err != nil {
		return nil, err
	}
	return rows, nil
}
