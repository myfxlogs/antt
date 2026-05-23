package repository

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
)

type MarketRegimeModelAudit struct {
	ID         uuid.UUID  `db:"id"`
	UserID     *uuid.UUID `db:"user_id"`
	ModelID    uuid.UUID  `db:"model_id"`
	Action     string     `db:"action"`
	BeforeJSON []byte     `db:"before_json"`
	AfterJSON  []byte     `db:"after_json"`
	CreatedAt  time.Time  `db:"created_at"`
}

type MarketRegimeModelAuditRepository struct {
	db *sqlx.DB
}

func NewMarketRegimeModelAuditRepository(db *sqlx.DB) *MarketRegimeModelAuditRepository {
	return &MarketRegimeModelAuditRepository{db: db}
}

func (r *MarketRegimeModelAuditRepository) Create(ctx context.Context, audit *MarketRegimeModelAudit) error {
	if audit.ID == uuid.Nil {
		audit.ID = uuid.New()
	}
	if audit.BeforeJSON == nil {
		audit.BeforeJSON = []byte(`null`)
	}
	if audit.AfterJSON == nil {
		audit.AfterJSON = []byte(`null`)
	}
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO market_regime_model_audits (id, user_id, model_id, action, before_json, after_json, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`, audit.ID, audit.UserID, audit.ModelID, audit.Action, audit.BeforeJSON, audit.AfterJSON, audit.CreatedAt)
	return err
}

func (r *MarketRegimeModelAuditRepository) ListByModel(ctx context.Context, modelID uuid.UUID, limit int) ([]MarketRegimeModelAudit, error) {
	var rows []MarketRegimeModelAudit
	err := r.db.SelectContext(ctx, &rows, `
		SELECT * FROM market_regime_model_audits WHERE model_id = $1 ORDER BY created_at DESC LIMIT $2
	`, modelID, limit)
	return rows, err
}
