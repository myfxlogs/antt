package research

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
)

// ResearchLineage is the repository model for research_lineage table.
type ResearchLineage struct {
	ID             uuid.UUID `db:"id"`
	NodeKind       string    `db:"node_kind"`
	NodeID         string    `db:"node_id"`
	ParentNodeKind *string   `db:"parent_node_kind"`
	ParentNodeID   *string   `db:"parent_node_id"`
	DataHash       *string   `db:"data_hash"`
	GitCommit      *string   `db:"git_commit"`
	CreatedAt      time.Time `db:"created_at"`
}

// ResearchLineageRepository manages research_lineage persistence.
type ResearchLineageRepository struct {
	db *sqlx.DB
}

func NewResearchLineageRepository(db *sqlx.DB) *ResearchLineageRepository {
	return &ResearchLineageRepository{db: db}
}

func (r *ResearchLineageRepository) Create(ctx context.Context, l *ResearchLineage) (uuid.UUID, error) {
	query := `
		INSERT INTO research_lineage (id, node_kind, node_id, parent_node_kind, parent_node_id, data_hash, git_commit)
		VALUES ($1,$2,$3,$4,$5,$6,$7) RETURNING id
	`
	if l.ID == uuid.Nil {
		l.ID = uuid.New()
	}
	var out uuid.UUID
	err := r.db.QueryRowxContext(ctx, query,
		l.ID, l.NodeKind, l.NodeID, l.ParentNodeKind, l.ParentNodeID, l.DataHash, l.GitCommit,
	).Scan(&out)
	return out, err
}

func (r *ResearchLineageRepository) GetByNode(ctx context.Context, nodeKind, nodeID string) (*ResearchLineage, error) {
	query := `SELECT * FROM research_lineage WHERE node_kind = $1 AND node_id = $2 ORDER BY created_at DESC LIMIT 1`
	var l ResearchLineage
	if err := r.db.GetContext(ctx, &l, query, nodeKind, nodeID); err != nil {
		return nil, err
	}
	return &l, nil
}

func (r *ResearchLineageRepository) ListByParent(ctx context.Context, parentKind, parentID string, limit int) ([]*ResearchLineage, error) {
	query := `SELECT * FROM research_lineage WHERE parent_node_kind = $1 AND parent_node_id = $2 ORDER BY created_at DESC`
	args := []interface{}{parentKind, parentID}
	if limit <= 0 {
		limit = 50
	}
	query += " LIMIT $" + itoa(3)
	args = append(args, limit)

	var rows []*ResearchLineage
	if err := r.db.SelectContext(ctx, &rows, query, args...); err != nil {
		return nil, err
	}
	return rows, nil
}

func (r *ResearchLineageRepository) ListAll(ctx context.Context, limit, offset int) ([]*ResearchLineage, error) {
	query := `SELECT * FROM research_lineage ORDER BY created_at DESC`
	args := []interface{}{}
	if limit <= 0 {
		limit = 50
	}
	if limit > 200 {
		limit = 200
	}
	if offset < 0 {
		offset = 0
	}
	query += " LIMIT $" + itoa(1)
	args = append(args, limit)
	query += " OFFSET $" + itoa(2)
	args = append(args, offset)

	var rows []*ResearchLineage
	if err := r.db.SelectContext(ctx, &rows, query, args...); err != nil {
		return nil, err
	}
	return rows, nil
}
