package research

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
)

// AuditLogEntry is the repository model for research_audit_log table.
type AuditLogEntry struct {
	ID          int64           `db:"id"`
	PrevHash    string          `db:"prev_hash"`
	CurrHash    string          `db:"curr_hash"`
	ActorID     uuid.UUID       `db:"actor_id"`
	Action      string          `db:"action"`
	SubjectKind string          `db:"subject_kind"`
	SubjectID   string          `db:"subject_id"`
	Payload     json.RawMessage `db:"payload"`
	CreatedAt   time.Time       `db:"created_at"`
}

// AuditLogRepository manages research_audit_log persistence.
type AuditLogRepository struct {
	db *sqlx.DB
}

func NewAuditLogRepository(db *sqlx.DB) *AuditLogRepository {
	return &AuditLogRepository{db: db}
}

func (r *AuditLogRepository) Create(ctx context.Context, entry *AuditLogEntry) error {
	query := `
		INSERT INTO research_audit_log (
			prev_hash, curr_hash, actor_id, action, subject_kind, subject_id, payload
		) VALUES ($1,$2,$3,$4,$5,$6,$7)
	`
	_, err := r.db.ExecContext(ctx, query,
		entry.PrevHash, entry.CurrHash, entry.ActorID, entry.Action,
		entry.SubjectKind, entry.SubjectID, entry.Payload,
	)
	return err
}

func (r *AuditLogRepository) GetLatest(ctx context.Context, subjectKind, subjectID string) (*AuditLogEntry, error) {
	query := `SELECT * FROM research_audit_log WHERE subject_kind = $1 AND subject_id = $2 ORDER BY id DESC LIMIT 1`
	var entry AuditLogEntry
	if err := r.db.GetContext(ctx, &entry, query, subjectKind, subjectID); err != nil {
		return nil, err
	}
	return &entry, nil
}

func (r *AuditLogRepository) ListBySubject(ctx context.Context, subjectKind, subjectID string, limit int) ([]*AuditLogEntry, error) {
	query := `SELECT * FROM research_audit_log WHERE subject_kind = $1 AND subject_id = $2 ORDER BY id DESC`
	args := []interface{}{subjectKind, subjectID}
	if limit <= 0 {
		limit = 50
	}
	query += " LIMIT $" + itoa(3)
	args = append(args, limit)

	var rows []*AuditLogEntry
	if err := r.db.SelectContext(ctx, &rows, query, args...); err != nil {
		return nil, err
	}
	return rows, nil
}
