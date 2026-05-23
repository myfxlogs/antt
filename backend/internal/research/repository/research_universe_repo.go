package research

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
)

// ResearchUniverse is the repository model for research_universe table.
type ResearchUniverse struct {
	ID        uuid.UUID       `db:"id"`
	Name      string          `db:"name"`
	OwnerID   uuid.UUID       `db:"owner_id"`
	AccountID uuid.UUID       `db:"account_id"`
	Spec      json.RawMessage `db:"spec"`
	CreatedAt time.Time       `db:"created_at"`
	UpdatedAt time.Time       `db:"updated_at"`
}

// ResearchUniverseRepository manages research_universe persistence.
type ResearchUniverseRepository struct {
	db *sqlx.DB
}

func NewResearchUniverseRepository(db *sqlx.DB) *ResearchUniverseRepository {
	return &ResearchUniverseRepository{db: db}
}

func (r *ResearchUniverseRepository) Create(ctx context.Context, u *ResearchUniverse) (uuid.UUID, error) {
	query := `
		INSERT INTO research_universe (id, name, owner_id, account_id, spec)
		VALUES ($1,$2,$3,$4,$5) RETURNING id
	`
	if u.ID == uuid.Nil {
		u.ID = uuid.New()
	}
	var out uuid.UUID
	err := r.db.QueryRowxContext(ctx, query, u.ID, u.Name, u.OwnerID, u.AccountID, u.Spec).Scan(&out)
	return out, err
}

func (r *ResearchUniverseRepository) GetByID(ctx context.Context, id uuid.UUID) (*ResearchUniverse, error) {
	query := `SELECT * FROM research_universe WHERE id = $1`
	var u ResearchUniverse
	if err := r.db.GetContext(ctx, &u, query, id); err != nil {
		return nil, err
	}
	return &u, nil
}

func (r *ResearchUniverseRepository) GetByName(ctx context.Context, ownerID uuid.UUID, name string) (*ResearchUniverse, error) {
	query := `SELECT * FROM research_universe WHERE owner_id = $1 AND name = $2`
	var u ResearchUniverse
	if err := r.db.GetContext(ctx, &u, query, ownerID, name); err != nil {
		return nil, err
	}
	return &u, nil
}

func (r *ResearchUniverseRepository) List(ctx context.Context, ownerID uuid.UUID, limit, offset int) ([]*ResearchUniverse, error) {
	query := `SELECT * FROM research_universe WHERE owner_id = $1 ORDER BY updated_at DESC`
	args := []interface{}{ownerID}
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

	var rows []*ResearchUniverse
	if err := r.db.SelectContext(ctx, &rows, query, args...); err != nil {
		return nil, err
	}
	return rows, nil
}

func (r *ResearchUniverseRepository) Update(ctx context.Context, u *ResearchUniverse) error {
	query := `UPDATE research_universe SET name=$2, account_id=$3, spec=$4, updated_at=CURRENT_TIMESTAMP WHERE id=$1`
	_, err := r.db.ExecContext(ctx, query, u.ID, u.Name, u.AccountID, u.Spec)
	return err
}

func (r *ResearchUniverseRepository) Delete(ctx context.Context, id uuid.UUID) error {
	query := `DELETE FROM research_universe WHERE id = $1`
	_, err := r.db.ExecContext(ctx, query, id)
	return err
}
