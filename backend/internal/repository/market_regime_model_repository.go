package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strconv"
	"time"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
)

var (
	ErrMarketRegimeModelNotFound = errors.New("market regime model not found")
	ErrNotDraft                  = errors.New("only draft models can be modified")
	ErrActiveModelExists         = errors.New("active model already exists for this user")
	ErrNoPreviousActive          = errors.New("no previous active version to rollback to")
)

type MarketRegimeModel struct {
	ID                uuid.UUID  `db:"id"`
	UserID            *uuid.UUID `db:"user_id"`
	Name              string     `db:"name"`
	Version           string     `db:"version"`
	ModelType         string     `db:"model_type"`
	Status            string     `db:"status"`
	ConfigJSON        []byte     `db:"config_json"`
	FeatureSchemaJSON []byte     `db:"feature_schema_json"`
	LabelSchemaJSON   []byte     `db:"label_schema_json"`
	MetricsJSON       []byte     `db:"metrics_json"`
	ArtifactURI       string     `db:"artifact_uri"`
	Description       string     `db:"description"`
	CreatedBy         *uuid.UUID `db:"created_by"`
	CreatedAt         time.Time  `db:"created_at"`
	UpdatedAt         time.Time  `db:"updated_at"`
	ActivatedAt       *time.Time `db:"activated_at"`
}

type RegimeConfig struct {
	TrendEfficiencyThreshold   float64 `json:"trend_efficiency_threshold"`
	TrendReturnThreshold       float64 `json:"trend_return_threshold"`
	HighVolatilityThreshold    float64 `json:"high_volatility_threshold"`
	AverageRangeThreshold      float64 `json:"average_range_threshold"`
	ConfidenceBase             float64 `json:"confidence_base"`
	ConfidenceEfficiencyWeight float64 `json:"confidence_efficiency_weight"`
	ConfidenceVolatilityWeight float64 `json:"confidence_volatility_weight"`
	ConfidenceCap              float64 `json:"confidence_cap"`
}

func DefaultRegimeConfig() RegimeConfig {
	return RegimeConfig{
		TrendEfficiencyThreshold:   0.45,
		TrendReturnThreshold:       0.01,
		HighVolatilityThreshold:    0.018,
		AverageRangeThreshold:      0.025,
		ConfidenceBase:             0.5,
		ConfidenceEfficiencyWeight: 0.35,
		ConfidenceVolatilityWeight: 8,
		ConfidenceCap:              0.95,
	}
}

type MarketRegimeModelRepository struct {
	db *sqlx.DB
}

func NewMarketRegimeModelRepository(db *sqlx.DB) *MarketRegimeModelRepository {
	return &MarketRegimeModelRepository{db: db}
}

func (r *MarketRegimeModelRepository) Create(ctx context.Context, row *MarketRegimeModel) error {
	if row.ID == uuid.Nil {
		row.ID = uuid.New()
	}
	if row.ConfigJSON == nil {
		row.ConfigJSON = []byte(`{}`)
	}
	if row.FeatureSchemaJSON == nil {
		row.FeatureSchemaJSON = []byte(`{}`)
	}
	if row.LabelSchemaJSON == nil {
		row.LabelSchemaJSON = []byte(`{}`)
	}
	if row.MetricsJSON == nil {
		row.MetricsJSON = []byte(`{}`)
	}
	now := time.Now().UTC()
	if row.CreatedAt.IsZero() {
		row.CreatedAt = now
	}
	if row.UpdatedAt.IsZero() {
		row.UpdatedAt = now
	}
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO market_regime_models (id,user_id,name,version,model_type,status,config_json,feature_schema_json,label_schema_json,metrics_json,artifact_uri,description,created_by,created_at,updated_at,activated_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16)
	`, row.ID, row.UserID, row.Name, row.Version, row.ModelType, row.Status, row.ConfigJSON, row.FeatureSchemaJSON, row.LabelSchemaJSON, row.MetricsJSON, row.ArtifactURI, row.Description, row.CreatedBy, row.CreatedAt, row.UpdatedAt, row.ActivatedAt)
	return err
}

func (r *MarketRegimeModelRepository) Get(ctx context.Context, userID *uuid.UUID, modelID uuid.UUID) (*MarketRegimeModel, error) {
	var row MarketRegimeModel
	var err error
	if userID == nil {
		err = r.db.GetContext(ctx, &row, `SELECT * FROM market_regime_models WHERE id = $1`, modelID)
	} else {
		err = r.db.GetContext(ctx, &row, `SELECT * FROM market_regime_models WHERE id = $1 AND user_id = $2`, modelID, *userID)
	}
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrMarketRegimeModelNotFound
	}
	return &row, err
}

func (r *MarketRegimeModelRepository) GetActive(ctx context.Context, userID *uuid.UUID) (*MarketRegimeModel, error) {
	query := `SELECT * FROM market_regime_models WHERE status = 'active' `
	args := []interface{}{}
	if userID == nil {
		query += `AND user_id IS NULL`
	} else {
		query += `AND (user_id = $1 OR user_id IS NULL)`
		args = append(args, *userID)
	}
	query += ` ORDER BY user_id NULLS LAST, activated_at DESC LIMIT 1`
	var row MarketRegimeModel
	err := r.db.GetContext(ctx, &row, query, args...)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrMarketRegimeModelNotFound
	}
	return &row, err
}

func (r *MarketRegimeModelRepository) List(ctx context.Context, userID *uuid.UUID, limit, offset int) ([]MarketRegimeModel, error) {
	var rows []MarketRegimeModel
	query := `SELECT * FROM market_regime_models WHERE 1=1`
	args := []interface{}{}

	if userID == nil {
		query += ` AND user_id IS NULL`
	} else {
		query += ` AND user_id = $1`
		args = append(args, *userID)
	}
	query += ` ORDER BY created_at DESC`
	if limit > 0 {
		query += ` LIMIT $` + strconv.Itoa(len(args)+1)
		args = append(args, limit)
	}
	if offset > 0 {
		query += ` OFFSET $` + strconv.Itoa(len(args)+1)
		args = append(args, offset)
	}
	err := r.db.SelectContext(ctx, &rows, query, args...)
	return rows, err
}

func (r *MarketRegimeModelRepository) UpdateConfig(ctx context.Context, modelID uuid.UUID, userID *uuid.UUID, configJSON []byte, description string) (*MarketRegimeModel, error) {
	row, err := r.Get(ctx, userID, modelID)
	if err != nil {
		return nil, err
	}
	if row.Status != "draft" {
		return nil, ErrNotDraft
	}
	row.ConfigJSON = configJSON
	row.Description = description
	row.UpdatedAt = time.Now().UTC()
	_, err = r.db.ExecContext(ctx, `
		UPDATE market_regime_models SET config_json = $1, description = $2, updated_at = $3 WHERE id = $4
	`, configJSON, description, row.UpdatedAt, modelID)
	if err != nil {
		return nil, err
	}
	return row, nil
}

func (r *MarketRegimeModelRepository) Activate(ctx context.Context, modelID uuid.UUID, userID *uuid.UUID) (*MarketRegimeModel, error) {
	row, err := r.Get(ctx, userID, modelID)
	if err != nil {
		return nil, err
	}
	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	// Archive current active
	now := time.Now().UTC()
	if userID == nil {
		_, _ = tx.ExecContext(ctx, `UPDATE market_regime_models SET status = 'archived', updated_at = $1 WHERE status = 'active' AND user_id IS NULL`, now)
	} else {
		_, _ = tx.ExecContext(ctx, `UPDATE market_regime_models SET status = 'archived', updated_at = $1 WHERE status = 'active' AND (user_id = $2 OR user_id IS NULL)`, now, *userID)
	}

	// Activate target
	row.Status = "active"
	row.ActivatedAt = &now
	row.UpdatedAt = now
	_, err = tx.ExecContext(ctx, `UPDATE market_regime_models SET status = 'active', activated_at = $1, updated_at = $2 WHERE id = $3`, now, now, modelID)
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return row, nil
}

func (r *MarketRegimeModelRepository) Archive(ctx context.Context, modelID uuid.UUID, userID *uuid.UUID) (*MarketRegimeModel, error) {
	row, err := r.Get(ctx, userID, modelID)
	if err != nil {
		return nil, err
	}
	if row.Status == "active" {
		return nil, errors.New("cannot archive active model; activate another first")
	}
	row.Status = "archived"
	row.UpdatedAt = time.Now().UTC()
	_, err = r.db.ExecContext(ctx, `UPDATE market_regime_models SET status = 'archived', updated_at = $1 WHERE id = $2`, row.UpdatedAt, modelID)
	if err != nil {
		return nil, err
	}
	return row, nil
}

func (r *MarketRegimeModelRepository) Rollback(ctx context.Context, modelID uuid.UUID, userID *uuid.UUID) (*MarketRegimeModel, error) {
	// Find the most recently active model (archived) excluding the current one
	query := `SELECT * FROM market_regime_models WHERE status = 'archived' AND id != $1 `
	args := []interface{}{modelID}
	if userID == nil {
		query += `AND user_id IS NULL`
	} else {
		query += `AND (user_id = $2 OR user_id IS NULL)`
		args = append(args, *userID)
	}
	query += ` ORDER BY activated_at DESC LIMIT 1`
	var prev MarketRegimeModel
	err := r.db.GetContext(ctx, &prev, query, args...)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNoPreviousActive
	}
	if err != nil {
		return nil, err
	}
	return r.Activate(ctx, prev.ID, userID)
}

func ParseRegimeConfig(jsonBytes []byte) (RegimeConfig, error) {
	cfg := DefaultRegimeConfig()
	if len(jsonBytes) > 0 && string(jsonBytes) != "{}" {
		if err := json.Unmarshal(jsonBytes, &cfg); err != nil {
			return cfg, err
		}
	}
	return cfg, nil
}
