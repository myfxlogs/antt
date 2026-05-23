package research

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
)

// ── Kline fetch models (per 数据集借鉴优化.md §5) ──

// KlineFetchPurpose describes the intent of a kline fetch request.
type KlineFetchPurpose string

const (
	KlineFetchPurposeDatasetBuild KlineFetchPurpose = "dataset_build"
	KlineFetchPurposeBacktest     KlineFetchPurpose = "backtest"
	KlineFetchPurposeChart        KlineFetchPurpose = "chart"
	KlineFetchPurposeIndicator    KlineFetchPurpose = "indicator"
)

// MarketDataSourceKind classifies a kline data source.
type MarketDataSourceKind string

const (
	MarketDataSourceKindDB              MarketDataSourceKind = "db"
	MarketDataSourceKindMTGateway       MarketDataSourceKind = "mt_gateway"
	MarketDataSourceKindExternalResearch MarketDataSourceKind = "external_research"
)

// ── Types ──

// KlineBar is a single OHLCV bar in the research domain.
type KlineBar struct {
	Symbol    string
	Timeframe string
	OpenTime  time.Time
	CloseTime time.Time
	Open      float64
	High      float64
	Low       float64
	Close     float64
	Volume    uint64
	Source    string // data source identifier (e.g. "db", "mt_gateway")
}

// KlineFetchRequest is the unified request for fetching kline data.
// It replaces the ad-hoc parameter lists previously used across KlineService.
type KlineFetchRequest struct {
	UserID    uuid.UUID
	AccountID uuid.UUID
	Symbol    string
	Timeframe string
	From      time.Time
	To        time.Time
	MinBars   int
	MaxBars   int
	Purpose   KlineFetchPurpose
}

// Validate checks mandatory fields and time range.
func (r *KlineFetchRequest) Validate() error {
	if r.Symbol == "" {
		return ErrMissingSymbol
	}
	if r.Timeframe == "" {
		return ErrMissingTimeframe
	}
	if r.From.IsZero() || r.To.IsZero() {
		return ErrMissingTimeRange
	}
	if !r.From.Before(r.To) {
		return ErrFromNotBeforeTo
	}
	if r.MinBars < 0 {
		r.MinBars = 0
	}
	return nil
}

// KlineFetchDiagnostics records per-fetch metadata for build diagnostics.
type KlineFetchDiagnostics struct {
	AccountID       uuid.UUID `json:"account_id"`
	Symbol          string    `json:"symbol"`
	Timeframe       string    `json:"timeframe"`
	RequestedFrom   time.Time `json:"requested_from"`
	RequestedTo     time.Time `json:"requested_to"`
	DBRows          int       `json:"db_rows"`
	RemoteAttempted bool      `json:"remote_attempted"`
	RemoteRows      int       `json:"remote_rows"`
	SourceName      string    `json:"source_name"`
	ErrorCode       string    `json:"error_code,omitempty"`
	ErrorMessage    string    `json:"error_message,omitempty"`
}

// KlineFetchResult wraps bars with source and diagnostics.
type KlineFetchResult struct {
	Bars        []*KlineBar
	Source      string
	SourceKind  MarketDataSourceKind
	Diagnostics KlineFetchDiagnostics
	Warnings    []string
}

// ── MarketDataSource interface ──

// MarketDataSource abstracts a single kline data source.
type MarketDataSource interface {
	Name() string
	Kind() MarketDataSourceKind
	FetchKlines(ctx context.Context, req *KlineFetchRequest) (*KlineFetchResult, error)
}

// ── Sentinel errors ──

var (
	ErrMissingSymbol     = fmt.Errorf("symbol is required")
	ErrMissingTimeframe  = fmt.Errorf("timeframe is required")
	ErrMissingTimeRange  = fmt.Errorf("from/to are required")
	ErrFromNotBeforeTo   = fmt.Errorf("from must be before to")
)