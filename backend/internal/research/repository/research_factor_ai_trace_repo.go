package research

import (
	"context"
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/lib/pq"
)

// FactorAITrace is the repository model for research_factor_ai_trace.
type FactorAITrace struct {
	TraceID         string         `db:"trace_id"`
	OwnerID         string         `db:"owner_id"`
	FactorID        string         `db:"factor_id"`
	ConversationID  string         `db:"conversation_id"`
	TurnID          string         `db:"turn_id"`
	RequestType     string         `db:"request_type"`
	UserInput       string         `db:"user_input"`
	ContextSummary  string         `db:"context_summary"`
	ModelProvider   string         `db:"model_provider"`
	ModelName       string         `db:"model_name"`
	PromptVersion   string         `db:"prompt_version"`
	ResponseSummary string         `db:"response_summary"`
	SourceNotes     string         `db:"source_notes"`
	Warnings        pq.StringArray `db:"warnings"`
	AcceptedFields  pq.StringArray `db:"accepted_fields"`
	CreatedAt       time.Time      `db:"created_at"`
}

// FactorAITraceRepository manages factor AI trace persistence.
type FactorAITraceRepository struct {
	db *sqlx.DB
}

func NewFactorAITraceRepository(db *sqlx.DB) *FactorAITraceRepository {
	return &FactorAITraceRepository{db: db}
}

func (r *FactorAITraceRepository) Create(ctx context.Context, t *FactorAITrace) error {
	warnings := t.Warnings
	if warnings == nil {
		warnings = pq.StringArray{}
	}
	acceptedFields := t.AcceptedFields
	if acceptedFields == nil {
		acceptedFields = pq.StringArray{}
	}
	query := `
		INSERT INTO research_factor_ai_trace (
			trace_id, owner_id, factor_id, conversation_id, turn_id,
			request_type, user_input, context_summary,
			model_provider, model_name, prompt_version,
			response_summary, source_notes, warnings, accepted_fields
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15)
	`
	_, err := r.db.ExecContext(ctx, query,
		t.TraceID, t.OwnerID, t.FactorID, t.ConversationID, t.TurnID,
		t.RequestType, t.UserInput, t.ContextSummary,
		t.ModelProvider, t.ModelName, t.PromptVersion,
		t.ResponseSummary, t.SourceNotes,
		warnings, acceptedFields,
	)
	return err
}

func (r *FactorAITraceRepository) GetByID(ctx context.Context, traceID string) (*FactorAITrace, error) {
	query := `SELECT * FROM research_factor_ai_trace WHERE trace_id = $1`
	var t FactorAITrace
	if err := r.db.GetContext(ctx, &t, query, traceID); err != nil {
		return nil, err
	}
	return &t, nil
}

func (r *FactorAITraceRepository) UpdateFactorID(ctx context.Context, traceID, factorID string) error {
	query := `UPDATE research_factor_ai_trace SET factor_id=$2 WHERE trace_id=$1`
	_, err := r.db.ExecContext(ctx, query, traceID, factorID)
	return err
}

func (r *FactorAITraceRepository) UpdateAcceptedFields(ctx context.Context, traceID string, fields []string) error {
	query := `UPDATE research_factor_ai_trace SET accepted_fields=$2 WHERE trace_id=$1`
	if fields == nil {
		fields = []string{}
	}
	_, err := r.db.ExecContext(ctx, query, traceID, pq.StringArray(fields))
	return err
}
