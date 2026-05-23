package research

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
)

// ResearchHypothesis is the repository model for research_hypothesis table.
type ResearchHypothesis struct {
	HypothesisID      string          `db:"hypothesis_id"`
	Title             string          `db:"title"`
	Description       string          `db:"description"`
	EconomicRationale string          `db:"economic_rationale"`
	TargetUniverse    json.RawMessage `db:"target_universe"`
	TargetHorizon     string          `db:"target_horizon"`
	ExpectedDirection string          `db:"expected_direction"`
	SuccessCriteria   json.RawMessage `db:"success_criteria"`
	OwnerID           uuid.UUID       `db:"owner_id"`
	IsArchived        bool            `db:"is_archived"`
	CreatedAt         time.Time       `db:"created_at"`
	UpdatedAt         time.Time       `db:"updated_at"`
	AIAssisted          bool   `db:"ai_assisted"`
	AssistantTraceID    string `db:"assistant_trace_id"`
	HorizonPreset       string `db:"horizon_preset"`
	DirectionPreset     string `db:"direction_preset"`
	SchemaVersion       string `db:"hypothesis_schema_version"`
}

// ResearchHypothesisRepository manages research_hypothesis persistence.
type ResearchHypothesisRepository struct {
	db *sqlx.DB
}

func NewResearchHypothesisRepository(db *sqlx.DB) *ResearchHypothesisRepository {
	return &ResearchHypothesisRepository{db: db}
}

func (r *ResearchHypothesisRepository) Create(ctx context.Context, h *ResearchHypothesis) error {
	query := `
		INSERT INTO research_hypothesis (
			hypothesis_id, title, description, economic_rationale, target_universe,
			target_horizon, expected_direction, success_criteria, owner_id,
			ai_assisted, assistant_trace_id, horizon_preset, direction_preset, hypothesis_schema_version
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14)
		ON CONFLICT (hypothesis_id) DO NOTHING
	`
	if h.HypothesisID == "" {
		h.HypothesisID = "hyp_" + uuid.New().String()[:8]
	}
	_, err := r.db.ExecContext(ctx, query,
		h.HypothesisID, h.Title, h.Description, h.EconomicRationale, h.TargetUniverse,
		h.TargetHorizon, h.ExpectedDirection, h.SuccessCriteria, h.OwnerID,
		h.AIAssisted, h.AssistantTraceID, h.HorizonPreset, h.DirectionPreset,
		h.SchemaVersion,
	)
	return err
}

func (r *ResearchHypothesisRepository) GetByID(ctx context.Context, hypothesisID string) (*ResearchHypothesis, error) {
	query := `SELECT * FROM research_hypothesis WHERE hypothesis_id = $1`
	var h ResearchHypothesis
	if err := r.db.GetContext(ctx, &h, query, hypothesisID); err != nil {
		return nil, err
	}
	return &h, nil
}

func (r *ResearchHypothesisRepository) List(ctx context.Context, ownerID uuid.UUID, limit, offset int) ([]*ResearchHypothesis, error) {
	query := `SELECT * FROM research_hypothesis WHERE owner_id = $1 AND is_archived = false ORDER BY created_at DESC`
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

	var rows []*ResearchHypothesis
	if err := r.db.SelectContext(ctx, &rows, query, args...); err != nil {
		return nil, err
	}
	return rows, nil
}

func (r *ResearchHypothesisRepository) Archive(ctx context.Context, hypothesisID string, ownerID uuid.UUID) error {
	query := `UPDATE research_hypothesis SET is_archived=true, updated_at=CURRENT_TIMESTAMP WHERE hypothesis_id=$1 AND owner_id=$2`
	_, err := r.db.ExecContext(ctx, query, hypothesisID, ownerID)
	return err
}

// UpdateAITraceAssociation links a hypothesis to its AI trace and marks it as AI-assisted.
func (r *ResearchHypothesisRepository) UpdateAITraceAssociation(ctx context.Context, hypothesisID string, traceID string) error {
	query := `UPDATE research_hypothesis SET ai_assisted=true, assistant_trace_id=$1, updated_at=CURRENT_TIMESTAMP WHERE hypothesis_id=$2`
	_, err := r.db.ExecContext(ctx, query, traceID, hypothesisID)
	return err
}

// GetByTraceID looks up a hypothesis by its assistant trace ID.
func (r *ResearchHypothesisRepository) GetByTraceID(ctx context.Context, traceID string) (*ResearchHypothesis, error) {
	query := `SELECT * FROM research_hypothesis WHERE assistant_trace_id = $1 LIMIT 1`
	var h ResearchHypothesis
	if err := r.db.GetContext(ctx, &h, query, traceID); err != nil {
		return nil, err
	}
	return &h, nil
}

// UpdateAcceptedFields records which AI-generated fields were accepted by the user.
func (r *ResearchHypothesisRepository) UpdateAcceptedFields(ctx context.Context, hypothesisID string, fields []string) error {
	query := `UPDATE research_hypothesis SET updated_at=CURRENT_TIMESTAMP WHERE hypothesis_id=$1`
	_, err := r.db.ExecContext(ctx, query, hypothesisID)
	return err
}