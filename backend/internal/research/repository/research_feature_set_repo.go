package research

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	"github.com/lib/pq"
)

// ResearchFeatureSet is the repository model for research_feature_set table.
type ResearchFeatureSet struct {
	ID          uuid.UUID `db:"id"`
	Name        string    `db:"name"`
	FactorIDs   []string  `db:"factor_ids"`
	Description string    `db:"description"`
	Status      string    `db:"status"`
	OwnerID     uuid.UUID `db:"owner_id"`
	CreatedAt   time.Time `db:"created_at"`
	UpdatedAt   time.Time `db:"updated_at"`
}

// ResearchFeatureSetRepository manages research_feature_set persistence.
type ResearchFeatureSetRepository struct {
	db *sqlx.DB
}

func NewResearchFeatureSetRepository(db *sqlx.DB) *ResearchFeatureSetRepository {
	return &ResearchFeatureSetRepository{db: db}
}

func (r *ResearchFeatureSetRepository) Create(ctx context.Context, fs *ResearchFeatureSet) (uuid.UUID, error) {
	query := `
		INSERT INTO research_feature_set (id, name, factor_ids, description, status, owner_id)
		VALUES ($1,$2,$3,$4,$5,$6) RETURNING id
	`
	if fs.ID == uuid.Nil {
		fs.ID = uuid.New()
	}
	if fs.Status == "" {
		fs.Status = "DRAFT"
	}
	var out uuid.UUID
	err := r.db.QueryRowxContext(ctx, query,
		fs.ID, fs.Name, pq.Array(fs.FactorIDs), fs.Description, fs.Status, fs.OwnerID,
	).Scan(&out)
	return out, err
}

func (r *ResearchFeatureSetRepository) GetByID(ctx context.Context, id uuid.UUID) (*ResearchFeatureSet, error) {
	query := `SELECT * FROM research_feature_set WHERE id = $1`
	var fs ResearchFeatureSet
	if err := r.db.GetContext(ctx, &fs, query, id); err != nil {
		return nil, err
	}
	return &fs, nil
}

func (r *ResearchFeatureSetRepository) List(ctx context.Context, ownerID uuid.UUID, limit, offset int) ([]*ResearchFeatureSet, error) {
	query := `SELECT * FROM research_feature_set WHERE owner_id = $1 ORDER BY updated_at DESC`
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

	var rows []*ResearchFeatureSet
	if err := r.db.SelectContext(ctx, &rows, query, args...); err != nil {
		return nil, err
	}
	return rows, nil
}

func (r *ResearchFeatureSetRepository) Update(ctx context.Context, fs *ResearchFeatureSet) error {
	query := `
		UPDATE research_feature_set SET
			name=$2, factor_ids=$3, description=$4, updated_at=CURRENT_TIMESTAMP
		WHERE id=$1
	`
	_, err := r.db.ExecContext(ctx, query,
		fs.ID, fs.Name, pq.Array(fs.FactorIDs), fs.Description,
	)
	return err
}

func (r *ResearchFeatureSetRepository) Delete(ctx context.Context, id uuid.UUID) error {
	query := `DELETE FROM research_feature_set WHERE id = $1`
	_, err := r.db.ExecContext(ctx, query, id)
	return err
}
