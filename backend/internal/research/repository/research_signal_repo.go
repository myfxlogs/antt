package research

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
)

// ResearchSignal is the repository model for research_signal table.
type ResearchSignal struct {
	SignalID     string    `db:"signal_id"`
	BaseFactorID string    `db:"base_factor_id"`
	Spec         []byte    `db:"spec"`
	Status       string    `db:"status"`
	OwnerID      uuid.UUID `db:"owner_id"`
	CreatedAt    time.Time `db:"created_at"`
	UpdatedAt    time.Time `db:"updated_at"`
}

// ResearchSignalRepository manages research_signal persistence.
type ResearchSignalRepository struct {
	db *sqlx.DB
}

func NewResearchSignalRepository(db *sqlx.DB) *ResearchSignalRepository {
	return &ResearchSignalRepository{db: db}
}

func (r *ResearchSignalRepository) Create(ctx context.Context, s *ResearchSignal) error {
	query := `
		INSERT INTO research_signal (signal_id, base_factor_id, spec, status, owner_id)
		VALUES ($1,$2,$3,$4,$5)
		ON CONFLICT (signal_id) DO NOTHING
	`
	_, err := r.db.ExecContext(ctx, query, s.SignalID, s.BaseFactorID, s.Spec, s.Status, s.OwnerID)
	return err
}

func (r *ResearchSignalRepository) List(ctx context.Context, status string, limit, offset int) ([]*ResearchSignal, error) {
	query := `SELECT * FROM research_signal WHERE 1=1`
	args := []interface{}{}
	idx := 1
	if status != "" {
		query += " AND status = $" + itoa(idx)
		args = append(args, status)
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

	var rows []*ResearchSignal
	if err := r.db.SelectContext(ctx, &rows, query, args...); err != nil {
		return nil, err
	}
	return rows, nil
}

func (r *ResearchSignalRepository) GetByID(ctx context.Context, signalID string) (*ResearchSignal, error) {
	query := `SELECT * FROM research_signal WHERE signal_id = $1`
	var s ResearchSignal
	if err := r.db.GetContext(ctx, &s, query, signalID); err != nil {
		return nil, err
	}
	return &s, nil
}

func (r *ResearchSignalRepository) UpdateStatus(ctx context.Context, signalID, status string) error {
	query := `UPDATE research_signal SET status=$2, updated_at=CURRENT_TIMESTAMP WHERE signal_id=$1`
	_, err := r.db.ExecContext(ctx, query, signalID, status)
	return err
}