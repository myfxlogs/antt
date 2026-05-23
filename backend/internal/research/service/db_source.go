package research

import (
	"context"
	"time"
)

// ── DBSource — kline data from local database ──

// DBKlineRepo is the minimal interface DBSource needs to query kline_data.
// Implemented by the server adapter bridging to service.KlineService.GetKlinesFromDB.
type DBKlineRepo interface {
	GetKlines(ctx context.Context, symbol, timeframe string, from, to time.Time, limit int) ([]*KlineBar, error)
}

// dbSource implements MarketDataSource using the local kline_data table.
type dbSource struct {
	repo DBKlineRepo
}

// NewDBSource creates a MarketDataSource backed by the local DB.
func NewDBSource(repo DBKlineRepo) MarketDataSource {
	return &dbSource{repo: repo}
}

func (s *dbSource) Name() string             { return "db" }
func (s *dbSource) Kind() MarketDataSourceKind { return MarketDataSourceKindDB }

func (s *dbSource) FetchKlines(ctx context.Context, req *KlineFetchRequest) (*KlineFetchResult, error) {
	diag := KlineFetchDiagnostics{
		AccountID:     req.AccountID,
		Symbol:        req.Symbol,
		Timeframe:     req.Timeframe,
		RequestedFrom: req.From,
		RequestedTo:   req.To,
		SourceName:    "db",
	}
	limit := req.MaxBars
	if limit <= 0 {
		limit = 5000
	}
	bars, err := s.repo.GetKlines(ctx, req.Symbol, req.Timeframe, req.From, req.To, limit)
	if err != nil {
		diag.ErrorCode = "db_query_failed"
		diag.ErrorMessage = err.Error()
		return &KlineFetchResult{Diagnostics: diag}, err
	}
	diag.DBRows = len(bars)
	// Mark source on each bar.
	for _, b := range bars {
		if b != nil {
			b.Source = "db"
		}
	}
	return &KlineFetchResult{
		Bars:        bars,
		Source:      "db",
		SourceKind:  MarketDataSourceKindDB,
		Diagnostics: diag,
	}, nil
}
