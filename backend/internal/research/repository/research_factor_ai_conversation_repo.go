package research

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	"github.com/lib/pq"
)

// FactorAIConversation is the repository model for research_factor_ai_conversation.
type FactorAIConversation struct {
	ConversationID    string          `db:"conversation_id"`
	OwnerID           uuid.UUID       `db:"owner_id"`
	Status            string          `db:"status"`
	WorkingDraft      json.RawMessage `db:"working_draft"`
	LastMissingFields pq.StringArray  `db:"last_missing_fields"`
	LastQuestions     pq.StringArray  `db:"last_questions"`
	LastWarnings      pq.StringArray  `db:"last_warnings"`
	LastSourceNotes   string          `db:"last_source_notes"`
	CreatedAt         time.Time       `db:"created_at"`
	UpdatedAt         time.Time       `db:"updated_at"`
}

// FactorAIConversationRepository manages factor AI conversation persistence.
type FactorAIConversationRepository struct {
	db *sqlx.DB
}

func NewFactorAIConversationRepository(db *sqlx.DB) *FactorAIConversationRepository {
	return &FactorAIConversationRepository{db: db}
}

func (r *FactorAIConversationRepository) Create(ctx context.Context, f *FactorAIConversation) error {
	if f.LastMissingFields == nil {
		f.LastMissingFields = pq.StringArray{}
	}
	if f.LastQuestions == nil {
		f.LastQuestions = pq.StringArray{}
	}
	if f.LastWarnings == nil {
		f.LastWarnings = pq.StringArray{}
	}
	query := `
		INSERT INTO research_factor_ai_conversation (
			conversation_id, owner_id, status, working_draft,
			last_missing_fields, last_questions, last_warnings, last_source_notes
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8)
	`
	_, err := r.db.ExecContext(ctx, query,
		f.ConversationID, f.OwnerID, f.Status, f.WorkingDraft,
		f.LastMissingFields, f.LastQuestions, f.LastWarnings, f.LastSourceNotes,
	)
	return err
}

func (r *FactorAIConversationRepository) GetByID(ctx context.Context, conversationID string) (*FactorAIConversation, error) {
	query := `SELECT * FROM research_factor_ai_conversation WHERE conversation_id = $1`
	var f FactorAIConversation
	if err := r.db.GetContext(ctx, &f, query, conversationID); err != nil {
		return nil, err
	}
	return &f, nil
}

func (r *FactorAIConversationRepository) UpdateWorkingDraft(
	ctx context.Context, conversationID string,
	draft json.RawMessage, missingFields, questions, warnings []string, sourceNotes string,
) error {
	if missingFields == nil {
		missingFields = []string{}
	}
	if questions == nil {
		questions = []string{}
	}
	if warnings == nil {
		warnings = []string{}
	}
	query := `UPDATE research_factor_ai_conversation
		SET working_draft=$2, last_missing_fields=$3, last_questions=$4,
		    last_warnings=$5, last_source_notes=$6, updated_at=CURRENT_TIMESTAMP
		WHERE conversation_id=$1`
	_, err := r.db.ExecContext(ctx, query,
		conversationID, draft,
		pq.StringArray(missingFields), pq.StringArray(questions),
		pq.StringArray(warnings), sourceNotes,
	)
	return err
}

func (r *FactorAIConversationRepository) UpdateStatus(ctx context.Context, conversationID, status string) error {
	query := `UPDATE research_factor_ai_conversation SET status=$2, updated_at=CURRENT_TIMESTAMP WHERE conversation_id=$1`
	_, err := r.db.ExecContext(ctx, query, conversationID, status)
	return err
}
