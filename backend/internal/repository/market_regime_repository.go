package repository

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	"github.com/lib/pq"
)

var ErrMarketRegimeNotFound = errors.New("market regime not found")

type MarketRegime struct {
	ID               uuid.UUID      `db:"id"`
	UserID           uuid.UUID      `db:"user_id"`
	AccountID        uuid.UUID      `db:"account_id"`
	Symbol           string         `db:"symbol"`
	Timeframe        string         `db:"timeframe"`
	Regime           string         `db:"regime"`
	Confidence       float64        `db:"confidence"`
	Features         []byte         `db:"features"`
	Segments         []byte         `db:"segments"`
	StrategyFamilies pq.StringArray `db:"strategy_families"`
	FromTime         *time.Time     `db:"from_time"`
	ToTime           *time.Time     `db:"to_time"`
	ModelVersion     string         `db:"model_version"`
	ModelID          *uuid.UUID     `db:"model_id"`
	InferenceSource  string         `db:"inference_source"`
	CreatedAt        time.Time      `db:"created_at"`
}

type MarketRegimeRepository struct {
	db *sqlx.DB
}

func NewMarketRegimeRepository(db *sqlx.DB) *MarketRegimeRepository {
	return &MarketRegimeRepository{db: db}
}

func (r *MarketRegimeRepository) Create(ctx context.Context, row *MarketRegime) error {
	if row.ID == uuid.Nil {
		row.ID = uuid.New()
	}
	if row.CreatedAt.IsZero() {
		row.CreatedAt = time.Now().UTC()
	}
	if len(row.Features) == 0 {
		row.Features = []byte(`{}`)
	}
	if len(row.Segments) == 0 {
		row.Segments = []byte(`[]`)
	}
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO market_regimes (id,user_id,account_id,symbol,timeframe,regime,confidence,features,segments,strategy_families,from_time,to_time,model_version,model_id,inference_source,created_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16)
	`, row.ID, row.UserID, row.AccountID, row.Symbol, row.Timeframe, row.Regime, row.Confidence, row.Features, row.Segments, row.StrategyFamilies, row.FromTime, row.ToTime, row.ModelVersion, row.ModelID, row.InferenceSource, row.CreatedAt)
	return err
}

func (r *MarketRegimeRepository) Get(ctx context.Context, userID, id uuid.UUID) (*MarketRegime, error) {
	var row MarketRegime
	err := r.db.GetContext(ctx, &row, `SELECT * FROM market_regimes WHERE id = $1 AND user_id = $2`, id, userID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrMarketRegimeNotFound
	}
	return &row, err
}

func (r *MarketRegimeRepository) GetLatest(ctx context.Context, userID uuid.UUID) (*MarketRegime, error) {
	var row MarketRegime
	err := r.db.GetContext(ctx, &row, `SELECT * FROM market_regimes WHERE user_id = $1 ORDER BY created_at DESC LIMIT 1`, userID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrMarketRegimeNotFound
	}
	return &row, err
}

// GetPrevious returns the second-to-last regime before the given regime ID
func (r *MarketRegimeRepository) GetPrevious(ctx context.Context, userID, excludeID uuid.UUID) (*MarketRegime, error) {
	var row MarketRegime
	err := r.db.GetContext(ctx, &row, `SELECT * FROM market_regimes WHERE user_id = $1 AND id != $2 ORDER BY created_at DESC LIMIT 1`, userID, excludeID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrMarketRegimeNotFound
	}
	return &row, err
}

// GetRecent returns the most recent N market regime records for the user.
func (r *MarketRegimeRepository) GetRecent(ctx context.Context, userID uuid.UUID, limit int) ([]*MarketRegime, error) {
	var rows []*MarketRegime
	err := r.db.SelectContext(ctx, &rows, `SELECT * FROM market_regimes WHERE user_id = $1 ORDER BY created_at DESC LIMIT $2`, userID, limit)
	return rows, err
}
