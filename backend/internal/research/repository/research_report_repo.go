package research

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
)

// ResearchReport is the repository model for research_report table.
type ResearchReport struct {
	ReportID      uuid.UUID       `db:"report_id"`
	ReportType    string          `db:"report_type"`
	BundleID      *string         `db:"bundle_id"`
	SubjectKind   *string         `db:"subject_kind"`
	SubjectID     *string         `db:"subject_id"`
	HypothesisID  *string         `db:"hypothesis_id"`
	DatasetID     *uuid.UUID      `db:"dataset_id"`
	MetricsJSON   json.RawMessage `db:"metrics_json"`
	SummaryText   string          `db:"summary_text"`
	SchemaVersion string          `db:"schema_version"`
	OwnerID       uuid.UUID       `db:"owner_id"`
	CreatedAt     time.Time       `db:"created_at"`
}

// ResearchReportRepository manages research_report persistence.
type ResearchReportRepository struct {
	db *sqlx.DB
}

func NewResearchReportRepository(db *sqlx.DB) *ResearchReportRepository {
	return &ResearchReportRepository{db: db}
}

func (r *ResearchReportRepository) Create(ctx context.Context, rep *ResearchReport) (uuid.UUID, error) {
	query := `
		INSERT INTO research_report (
			report_id, report_type, bundle_id, subject_kind, subject_id,
			hypothesis_id, dataset_id, metrics_json, summary_text, schema_version, owner_id
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11) RETURNING report_id
	`
	if rep.ReportID == uuid.Nil {
		rep.ReportID = uuid.New()
	}
	if rep.SchemaVersion == "" {
		rep.SchemaVersion = "1.0"
	}
	var out uuid.UUID
	err := r.db.QueryRowxContext(ctx, query,
		rep.ReportID, rep.ReportType, rep.BundleID, rep.SubjectKind, rep.SubjectID,
		rep.HypothesisID, rep.DatasetID, rep.MetricsJSON, rep.SummaryText, rep.SchemaVersion, rep.OwnerID,
	).Scan(&out)
	return out, err
}

func (r *ResearchReportRepository) GetByID(ctx context.Context, reportID uuid.UUID) (*ResearchReport, error) {
	query := `SELECT * FROM research_report WHERE report_id = $1`
	var rep ResearchReport
	if err := r.db.GetContext(ctx, &rep, query, reportID); err != nil {
		return nil, err
	}
	return &rep, nil
}

func (r *ResearchReportRepository) List(ctx context.Context, ownerID uuid.UUID, reportType string, limit, offset int) ([]*ResearchReport, error) {
	query := `SELECT * FROM research_report WHERE owner_id = $1`
	args := []interface{}{ownerID}
	idx := 2
	if reportType != "" {
		query += " AND report_type = $" + itoa(idx)
		args = append(args, reportType)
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

	var rows []*ResearchReport
	if err := r.db.SelectContext(ctx, &rows, query, args...); err != nil {
		return nil, err
	}
	return rows, nil
}

func (r *ResearchReportRepository) ListBySubject(ctx context.Context, subjectKind, subjectID string, limit, offset int) ([]*ResearchReport, error) {
	query := `SELECT * FROM research_report WHERE subject_kind = $1 AND subject_id = $2`
	args := []interface{}{subjectKind, subjectID}
	idx := 3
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

	var rows []*ResearchReport
	if err := r.db.SelectContext(ctx, &rows, query, args...); err != nil {
		return nil, err
	}
	return rows, nil
}
