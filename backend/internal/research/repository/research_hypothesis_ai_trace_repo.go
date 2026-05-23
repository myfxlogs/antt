package research

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	"github.com/lib/pq"
)

// ResearchHypothesisAITrace is the repository model for research_hypothesis_ai_trace table.
type ResearchHypothesisAITrace struct {
	TraceID         string         `db:"trace_id"`
	OwnerID         uuid.UUID      `db:"owner_id"`
	HypothesisID    string         `db:"hypothesis_id"`
	RequestType     string         `db:"request_type"`
	UserInput       string         `db:"user_input"`
	ContextSummary  string         `db:"context_summary"`
	ModelName       string         `db:"model_name"`
	ModelProvider   string         `db:"model_provider"`
	PromptVersion   string         `db:"prompt_version"`
	ResponseSummary string         `db:"response_summary"`
	SourceNotes     string         `db:"source_notes"`
	Warnings        pq.StringArray `db:"warnings"`
	AcceptedFields  pq.StringArray `db:"accepted_fields"`
	ConversationID  string         `db:"conversation_id"`
	TurnID          string         `db:"turn_id"`
	CreatedAt       time.Time      `db:"created_at"`
}

// ResearchHypothesisAITraceRepository manages research_hypothesis_ai_trace persistence.
type ResearchHypothesisAITraceRepository struct {
	db *sqlx.DB
}

// NewResearchHypothesisAITraceRepository creates a new AI trace repository.
func NewResearchHypothesisAITraceRepository(db *sqlx.DB) *ResearchHypothesisAITraceRepository {
	return &ResearchHypothesisAITraceRepository{db: db}
}

// Create inserts a new AI trace record.
func (r *ResearchHypothesisAITraceRepository) Create(ctx context.Context, t *ResearchHypothesisAITrace) error {
	query := `
		INSERT INTO research_hypothesis_ai_trace (
			trace_id, owner_id, hypothesis_id, request_type, user_input,
			context_summary, model_name, model_provider, prompt_version,
			response_summary, source_notes, warnings, accepted_fields,
			conversation_id, turn_id
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15)
	`
	if t.TraceID == "" {
		t.TraceID = "trace_" + uuid.New().String()[:8]
	}
	if t.Warnings == nil {
		t.Warnings = pq.StringArray{}
	}
	if t.AcceptedFields == nil {
		t.AcceptedFields = pq.StringArray{}
	}
	_, err := r.db.ExecContext(ctx, query,
		t.TraceID, t.OwnerID, t.HypothesisID, t.RequestType, t.UserInput,
		t.ContextSummary, t.ModelName, t.ModelProvider, t.PromptVersion,
		t.ResponseSummary, t.SourceNotes, t.Warnings, t.AcceptedFields,
		t.ConversationID, t.TurnID,
	)
	if err == nil {
		return nil
	}
	if !strings.Contains(err.Error(), "conversation_id") && !strings.Contains(err.Error(), "turn_id") {
		return err
	}
	legacyQuery := `
		INSERT INTO research_hypothesis_ai_trace (
			trace_id, owner_id, hypothesis_id, request_type, user_input,
			context_summary, model_name, model_provider, prompt_version,
			response_summary, source_notes, warnings, accepted_fields
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13)
	`
	_, err = r.db.ExecContext(ctx, legacyQuery,
		t.TraceID, t.OwnerID, t.HypothesisID, t.RequestType, t.UserInput,
		t.ContextSummary, t.ModelName, t.ModelProvider, t.PromptVersion,
		t.ResponseSummary, t.SourceNotes, t.Warnings, t.AcceptedFields,
	)
	return err
}

// GetByID retrieves a trace by its ID.
func (r *ResearchHypothesisAITraceRepository) GetByID(ctx context.Context, traceID string) (*ResearchHypothesisAITrace, error) {
	query := `SELECT * FROM research_hypothesis_ai_trace WHERE trace_id = $1`
	var t ResearchHypothesisAITrace
	if err := r.db.GetContext(ctx, &t, query, traceID); err != nil {
		return nil, err
	}
	return &t, nil
}

// GetByHypothesisID retrieves all traces for a given hypothesis.
func (r *ResearchHypothesisAITraceRepository) GetByHypothesisID(ctx context.Context, hypothesisID string) ([]*ResearchHypothesisAITrace, error) {
	query := `SELECT * FROM research_hypothesis_ai_trace WHERE hypothesis_id = $1 ORDER BY created_at DESC`
	var traces []*ResearchHypothesisAITrace
	if err := r.db.SelectContext(ctx, &traces, query, hypothesisID); err != nil {
		return nil, err
	}
	return traces, nil
}

// ListByOwner retrieves traces for a user, ordered by recency.
func (r *ResearchHypothesisAITraceRepository) ListByOwner(ctx context.Context, ownerID uuid.UUID, limit int) ([]*ResearchHypothesisAITrace, error) {
	if limit <= 0 {
		limit = 50
	}
	if limit > 200 {
		limit = 200
	}
	query := `SELECT * FROM research_hypothesis_ai_trace WHERE owner_id = $1 ORDER BY created_at DESC LIMIT $2`
	var traces []*ResearchHypothesisAITrace
	if err := r.db.SelectContext(ctx, &traces, query, ownerID, limit); err != nil {
		return nil, err
	}
	return traces, nil
}

// UpdateHypothesisID associates a trace with a hypothesis after user confirmation.
func (r *ResearchHypothesisAITraceRepository) UpdateHypothesisID(ctx context.Context, traceID string, hypothesisID string) error {
	query := `UPDATE research_hypothesis_ai_trace SET hypothesis_id = $1 WHERE trace_id = $2`
	_, err := r.db.ExecContext(ctx, query, hypothesisID, traceID)
	return err
}

// UpdateAcceptedFields records which AI-generated fields were accepted by the user.
func (r *ResearchHypothesisAITraceRepository) UpdateAcceptedFields(ctx context.Context, traceID string, fields []string) error {
	query := `UPDATE research_hypothesis_ai_trace SET accepted_fields = $1 WHERE trace_id = $2`
	_, err := r.db.ExecContext(ctx, query, pq.Array(fields), traceID)
	return err
}
