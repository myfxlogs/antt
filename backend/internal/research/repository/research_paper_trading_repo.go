package research

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
)

// PaperTradingRun is the repository model for research_paper_trading table.
type PaperTradingRun struct {
	ID           uuid.UUID       `db:"id"`
	SubjectKind  string          `db:"subject_kind"`
	SubjectID    string          `db:"subject_id"`
	HypothesisID *string         `db:"hypothesis_id"`
	StartAt      time.Time       `db:"start_at"`
	EndAt        *time.Time      `db:"end_at"`
	MetricsJSON  json.RawMessage `db:"metrics_json"`
	BiasJSON     json.RawMessage `db:"bias_json"`
	Status       string          `db:"status"`
	CreatedAt    time.Time       `db:"created_at"`
	UpdatedAt    time.Time       `db:"updated_at"`
}

// PaperTradingRepository manages research_paper_trading persistence.
type PaperTradingRepository struct {
	db *sqlx.DB
}

func NewPaperTradingRepository(db *sqlx.DB) *PaperTradingRepository {
	return &PaperTradingRepository{db: db}
}

func (r *PaperTradingRepository) Create(ctx context.Context, pt *PaperTradingRun) (uuid.UUID, error) {
	query := `
		INSERT INTO research_paper_trading (
			id, subject_kind, subject_id, hypothesis_id, start_at, end_at,
			metrics_json, bias_json, status
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9) RETURNING id
	`
	if pt.ID == uuid.Nil {
		pt.ID = uuid.New()
	}
	if pt.Status == "" {
		pt.Status = "running"
	}
	var out uuid.UUID
	err := r.db.QueryRowxContext(ctx, query,
		pt.ID, pt.SubjectKind, pt.SubjectID, pt.HypothesisID, pt.StartAt, pt.EndAt,
		pt.MetricsJSON, pt.BiasJSON, pt.Status,
	).Scan(&out)
	return out, err
}

func (r *PaperTradingRepository) GetByID(ctx context.Context, id uuid.UUID) (*PaperTradingRun, error) {
	query := `SELECT * FROM research_paper_trading WHERE id = $1`
	var pt PaperTradingRun
	if err := r.db.GetContext(ctx, &pt, query, id); err != nil {
		return nil, err
	}
	return &pt, nil
}

func (r *PaperTradingRepository) ListBySubject(ctx context.Context, subjectKind, subjectID string, limit, offset int) ([]*PaperTradingRun, error) {
	query := `SELECT * FROM research_paper_trading WHERE subject_kind = $1 AND subject_id = $2 ORDER BY created_at DESC`
	args := []interface{}{subjectKind, subjectID}
	idx := 3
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

	var rows []*PaperTradingRun
	if err := r.db.SelectContext(ctx, &rows, query, args...); err != nil {
		return nil, err
	}
	return rows, nil
}

func (r *PaperTradingRepository) UpdateStatus(ctx context.Context, id uuid.UUID, status string) error {
	query := `UPDATE research_paper_trading SET status=$2, updated_at=CURRENT_TIMESTAMP WHERE id=$1`
	_, err := r.db.ExecContext(ctx, query, id, status)
	return err
}

func (r *PaperTradingRepository) UpdateMetrics(ctx context.Context, id uuid.UUID, metrics, bias json.RawMessage) error {
	query := `UPDATE research_paper_trading SET metrics_json=$2, bias_json=$3, updated_at=CURRENT_TIMESTAMP WHERE id=$1`
	_, err := r.db.ExecContext(ctx, query, id, metrics, bias)
	return err
}
