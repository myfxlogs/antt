package research

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/lib/pq"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
)

// ResearchDataset is the repository model for research_dataset table.
type ResearchDataset struct {
	ID                 uuid.UUID       `db:"id"`
	UserID             uuid.UUID       `db:"user_id"`
	Kind               string          `db:"kind"`
	AccountID          uuid.UUID       `db:"account_id"`
	UniverseID         *uuid.UUID      `db:"universe_id"`
	Symbols            pq.StringArray  `db:"symbols"`
	Timeframe          string          `db:"timeframe"`
	SecondaryTFs       pq.StringArray  `db:"secondary_tfs"`
	RangeFrom          time.Time       `db:"range_from"`
	RangeTo            time.Time       `db:"range_to"`
	RowCount           int             `db:"row_count"`
	PerSymbolRows      json.RawMessage `db:"per_symbol_rows"`
	SHA256             string          `db:"sha256"`
	Warnings           json.RawMessage `db:"warnings"`
	DataQuality        json.RawMessage `db:"data_quality"`
	CostProfile        json.RawMessage `db:"cost_profile"`
	CanonicalClock     string          `db:"canonical_clock"`
	HypothesisID       *string         `db:"hypothesis_id"`
	BuiltAt            time.Time       `db:"built_at"`
	InvalidatedAt      *time.Time      `db:"invalidated_at"`
	InvalidatedReason  *string         `db:"invalidated_reason"`
	BuildDiagnosticsID *uuid.UUID      `db:"build_diagnostics_id"`
	CreatedAt          time.Time       `db:"created_at"`
	UpdatedAt          time.Time       `db:"updated_at"`
}

// ResearchDatasetRepository manages research_dataset persistence.
type ResearchDatasetRepository struct {
	db *sqlx.DB
}

func NewResearchDatasetRepository(db *sqlx.DB) *ResearchDatasetRepository {
	return &ResearchDatasetRepository{db: db}
}

func (r *ResearchDatasetRepository) Create(ctx context.Context, ds *ResearchDataset) (uuid.UUID, error) {
	query := `
		INSERT INTO research_dataset (
			id, user_id, kind, account_id, universe_id, symbols, timeframe,
			secondary_tfs, range_from, range_to, row_count, per_symbol_rows,
			sha256, warnings, data_quality, cost_profile, canonical_clock,
			hypothesis_id, built_at, invalidated_at, invalidated_reason
		) VALUES (
			$1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18,$19,$20,$21
		) RETURNING id
	`
	if ds.ID == uuid.Nil {
		ds.ID = uuid.New()
	}
	var out uuid.UUID
	err := r.db.QueryRowxContext(ctx, query,
		ds.ID, ds.UserID, ds.Kind, ds.AccountID, ds.UniverseID, ds.Symbols, ds.Timeframe,
		ds.SecondaryTFs, ds.RangeFrom, ds.RangeTo, ds.RowCount, ds.PerSymbolRows,
		ds.SHA256, ds.Warnings, ds.DataQuality, ds.CostProfile, ds.CanonicalClock,
		ds.HypothesisID, ds.BuiltAt, ds.InvalidatedAt, ds.InvalidatedReason,
	).Scan(&out)
	return out, err
}

func (r *ResearchDatasetRepository) GetByID(ctx context.Context, id uuid.UUID) (*ResearchDataset, error) {
	query := `SELECT * FROM research_dataset WHERE id = $1`
	var ds ResearchDataset
	if err := r.db.GetContext(ctx, &ds, query, id); err != nil {
		return nil, err
	}
	return &ds, nil
}

func (r *ResearchDatasetRepository) List(
	ctx context.Context, userID uuid.UUID, kind *string, hypothesisID *string,
	limit, offset int,
) ([]*ResearchDataset, error) {
	query := `SELECT * FROM research_dataset WHERE user_id = $1`
	args := []interface{}{userID}
	idx := 2
	if kind != nil && *kind != "" {
		query += " AND kind = $" + itoa(idx)
		args = append(args, *kind)
		idx++
	}
	if hypothesisID != nil && *hypothesisID != "" {
		query += " AND hypothesis_id = $" + itoa(idx)
		args = append(args, *hypothesisID)
		idx++
	}
	query += " ORDER BY built_at DESC"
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

	var rows []*ResearchDataset
	if err := r.db.SelectContext(ctx, &rows, query, args...); err != nil {
		return nil, err
	}
	return rows, nil
}

func (r *ResearchDatasetRepository) Update(ctx context.Context, ds *ResearchDataset) error {
	query := `
		UPDATE research_dataset SET
			row_count=$2, per_symbol_rows=$3, sha256=$4, warnings=$5,
			data_quality=$6, cost_profile=$7, updated_at=CURRENT_TIMESTAMP
		WHERE id = $1
	`
	_, err := r.db.ExecContext(ctx, query,
		ds.ID, ds.RowCount, ds.PerSymbolRows, ds.SHA256,
		ds.Warnings, ds.DataQuality, ds.CostProfile,
	)
	return err
}

// UpdateDiagnosticsID sets the build_diagnostics_id reference on a dataset.
func (r *ResearchDatasetRepository) UpdateDiagnosticsID(ctx context.Context, datasetID, diagID uuid.UUID) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE research_dataset SET build_diagnostics_id=$2, updated_at=CURRENT_TIMESTAMP WHERE id=$1`,
		datasetID, diagID)
	return err
}

func (r *ResearchDatasetRepository) Invalidate(ctx context.Context, id uuid.UUID, reason string) error {
	query := `UPDATE research_dataset SET invalidated_at=CURRENT_TIMESTAMP, invalidated_reason=$2, updated_at=CURRENT_TIMESTAMP WHERE id=$1`
	_, err := r.db.ExecContext(ctx, query, id, reason)
	return err
}

func (r *ResearchDatasetRepository) Delete(ctx context.Context, id uuid.UUID) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM research_dataset WHERE id = $1`, id)
	return err
}

// ResearchDatasetBar is a frozen OHLCV bar inside a research dataset.
type ResearchDatasetBar struct {
	ID         int64     `db:"id"`
	DatasetID  uuid.UUID `db:"dataset_id"`
	Symbol     string    `db:"symbol"`
	Timeframe  string    `db:"timeframe"`
	OpenTime   time.Time `db:"open_time"`
	CloseTime  time.Time `db:"close_time"`
	OpenPrice  float64   `db:"open_price"`
	HighPrice  float64   `db:"high_price"`
	LowPrice   float64   `db:"low_price"`
	ClosePrice float64   `db:"close_price"`
	TickVolume int64     `db:"tick_volume"`
	CreatedAt  time.Time `db:"created_at"`
}

// BatchInsertBars stores frozen OHLCV bars for a dataset.
func (r *ResearchDatasetRepository) BatchInsertBars(ctx context.Context, bars []*ResearchDatasetBar) error {
	if len(bars) == 0 {
		return nil
	}
	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	const cols = 10
	const chunkSize = 500
	for start := 0; start < len(bars); start += chunkSize {
		end := start + chunkSize
		if end > len(bars) {
			end = len(bars)
		}
		var query strings.Builder
		query.WriteString(`
			INSERT INTO research_dataset_bars (
				dataset_id, symbol, timeframe, open_time, close_time,
				open_price, high_price, low_price, close_price, tick_volume
			) VALUES `)
		args := make([]interface{}, 0, (end-start)*cols)
		row := 0
		for _, b := range bars[start:end] {
			if b == nil {
				continue
			}
			if row > 0 {
				query.WriteString(",")
			}
			base := row*cols + 1
			query.WriteString(fmt.Sprintf(
				"($%d,$%d,$%d,$%d,$%d,$%d,$%d,$%d,$%d,$%d)",
				base, base+1, base+2, base+3, base+4, base+5, base+6, base+7, base+8, base+9,
			))
			args = append(args,
				b.DatasetID, b.Symbol, b.Timeframe, b.OpenTime, b.CloseTime,
				b.OpenPrice, b.HighPrice, b.LowPrice, b.ClosePrice, b.TickVolume,
			)
			row++
		}
		if row == 0 {
			continue
		}
		if _, err := tx.ExecContext(ctx, query.String(), args...); err != nil {
			return fmt.Errorf("batch insert bars: %w", err)
		}
	}
	return tx.Commit()
}

// ListBars returns frozen bars for a dataset ordered by open_time.
func (r *ResearchDatasetRepository) ListBars(ctx context.Context, datasetID uuid.UUID, limit int) ([]*ResearchDatasetBar, error) {
	query := `SELECT * FROM research_dataset_bars WHERE dataset_id = $1 ORDER BY open_time ASC`
	args := []interface{}{datasetID}
	if limit > 0 {
		query += " LIMIT $" + itoa(2)
		args = append(args, limit)
	}
	var rows []*ResearchDatasetBar
	if err := r.db.SelectContext(ctx, &rows, query, args...); err != nil {
		return nil, err
	}
	return rows, nil
}

func itoa(i int) string { return strconv.Itoa(i) }
