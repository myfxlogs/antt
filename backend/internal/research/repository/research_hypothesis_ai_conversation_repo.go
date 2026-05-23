package research

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	"github.com/lib/pq"
)

// ResearchHypothesisAIConversation is the repository model for research_hypothesis_ai_conversation.
type ResearchHypothesisAIConversation struct {
	ConversationID    string          `db:"conversation_id"`
	OwnerID           uuid.UUID       `db:"owner_id"`
	Status            string          `db:"status"` // active, finalized, abandoned, expired
	WorkingDraft      json.RawMessage `db:"working_draft"`
	LastMissingFields pq.StringArray `db:"last_missing_fields"`
	LastSourceNotes   string         `db:"last_source_notes"`
	LastWarnings      pq.StringArray `db:"last_warnings"`
	CreatedAt         time.Time       `db:"created_at"`
	UpdatedAt         time.Time       `db:"updated_at"`
	ClosedAt          *time.Time      `db:"closed_at"`
}

// ResearchHypothesisAIConversationRepository manages conversation persistence.
type ResearchHypothesisAIConversationRepository struct {
	db *sqlx.DB
}

// NewResearchHypothesisAIConversationRepository creates a new conversation repository.
func NewResearchHypothesisAIConversationRepository(db *sqlx.DB) *ResearchHypothesisAIConversationRepository {
	return &ResearchHypothesisAIConversationRepository{db: db}
}

// Create inserts a new conversation.
func (r *ResearchHypothesisAIConversationRepository) Create(ctx context.Context, c *ResearchHypothesisAIConversation) error {
	query := `
		INSERT INTO research_hypothesis_ai_conversation (
			conversation_id, owner_id, status, working_draft,
			last_missing_fields, last_source_notes, last_warnings
		) VALUES ($1,$2,$3,$4,$5,$6,$7)
	`
	if c.ConversationID == "" {
		c.ConversationID = "conv_" + uuid.New().String()[:8]
	}
	if c.LastMissingFields == nil {
		c.LastMissingFields = pq.StringArray{}
	}
	if c.LastWarnings == nil {
		c.LastWarnings = pq.StringArray{}
	}
	_, err := r.db.ExecContext(ctx, query,
		c.ConversationID, c.OwnerID, c.Status,
		c.WorkingDraft, c.LastMissingFields,
		c.LastSourceNotes, c.LastWarnings,
	)
	return err
}

// GetByID retrieves a conversation by its ID.
func (r *ResearchHypothesisAIConversationRepository) GetByID(ctx context.Context, conversationID string) (*ResearchHypothesisAIConversation, error) {
	query := `SELECT * FROM research_hypothesis_ai_conversation WHERE conversation_id = $1`
	var c ResearchHypothesisAIConversation
	if err := r.db.GetContext(ctx, &c, query, conversationID); err != nil {
		return nil, err
	}
	return &c, nil
}

// UpdateWorkingDraft updates the working draft and last-known metadata.
func (r *ResearchHypothesisAIConversationRepository) UpdateWorkingDraft(ctx context.Context, conversationID string, draft json.RawMessage, missingFields, warnings []string, sourceNotes string) error {
	query := `
		UPDATE research_hypothesis_ai_conversation
		SET working_draft = $1, last_missing_fields = $2, last_warnings = $3,
		    last_source_notes = $4, updated_at = CURRENT_TIMESTAMP
		WHERE conversation_id = $5
	`
	_, err := r.db.ExecContext(ctx, query, draft, pq.Array(missingFields), pq.Array(warnings), sourceNotes, conversationID)
	return err
}

// UpdateStatus changes the conversation status (finalized/abandoned/expired).
func (r *ResearchHypothesisAIConversationRepository) UpdateStatus(ctx context.Context, conversationID string, status string) error {
	query := `UPDATE research_hypothesis_ai_conversation SET status = $1, updated_at = CURRENT_TIMESTAMP`
	args := []interface{}{status}
	if status != "active" {
		query += `, closed_at = CURRENT_TIMESTAMP`
	}
	query += ` WHERE conversation_id = $` + itoa(len(args)+1)
	args = append(args, conversationID)
	_, err := r.db.ExecContext(ctx, query, args...)
	return err
}

// ListActiveByOwner retrieves active conversations for a user.
func (r *ResearchHypothesisAIConversationRepository) ListActiveByOwner(ctx context.Context, ownerID uuid.UUID) ([]*ResearchHypothesisAIConversation, error) {
	query := `SELECT * FROM research_hypothesis_ai_conversation WHERE owner_id = $1 AND status = 'active' ORDER BY created_at DESC`
	var convs []*ResearchHypothesisAIConversation
	if err := r.db.SelectContext(ctx, &convs, query, ownerID); err != nil {
		return nil, err
	}
	return convs, nil
}
