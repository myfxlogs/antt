package research

import (
	"context"

	"github.com/google/uuid"
)

// ── MarketDataService — orchestrates kline data sources ──
//
// MarketDataService is the single entry point for research kline data.
// It tries sources in priority order (DB → MT gateway → …).
// Each source implements MarketDataSource and returns KlineFetchResult
// with diagnostics.

// MarketDataService orchestrates kline fetch across multiple data sources.
type MarketDataService interface {
	// FetchKlines retrieves kline data using the configured source chain.
	// Sources are tried in priority order; first successful result wins.
	// Diagnostics from all attempted sources are merged into the result.
	FetchKlines(ctx context.Context, req *KlineFetchRequest) (*KlineFetchResult, error)
}

// marketDataService is the default orchestrator implementation.
type marketDataService struct {
	sources []MarketDataSource
}

// NewMarketDataService creates an orchestrator with the given source chain.
// Sources are tried in order; typically [DBSource, MTGatewaySource].
func NewMarketDataService(sources ...MarketDataSource) MarketDataService {
	return &marketDataService{sources: sources}
}

func (s *marketDataService) FetchKlines(ctx context.Context, req *KlineFetchRequest) (*KlineFetchResult, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	// Ensure account fields are set for gateway sources.
	if req.AccountID == uuid.Nil && req.UserID == uuid.Nil {
		// DB-only path may skip account; gateway will fail later if needed.
	}

	var lastErr error
	var mergedDiags []KlineFetchDiagnostics

	for _, src := range s.sources {
		res, err := src.FetchKlines(ctx, req)
		if err != nil {
			lastErr = err
			continue
		}
		if res != nil && len(res.Bars) > 0 {
			// First source with data wins.
			if len(mergedDiags) > 0 {
				res.Diagnostics = mergeDiagnostics(append(mergedDiags, res.Diagnostics))
			}
			return res, nil
		}
		if res != nil {
			mergedDiags = append(mergedDiags, res.Diagnostics)
		}
	}

	// No source returned data.
	if lastErr != nil {
		return nil, lastErr
	}
	return &KlineFetchResult{
		Diagnostics: mergeDiagnostics(mergedDiags),
		Warnings:    []string{"all data sources returned empty results"},
	}, nil
}

// mergeDiagnostics combines multiple diagnostics into one summary.
func mergeDiagnostics(diags []KlineFetchDiagnostics) KlineFetchDiagnostics {
	if len(diags) == 0 {
		return KlineFetchDiagnostics{}
	}
	merged := diags[0]
	for _, d := range diags[1:] {
		merged.DBRows += d.DBRows
		merged.RemoteRows += d.RemoteRows
		if d.RemoteAttempted {
			merged.RemoteAttempted = true
		}
		if d.SourceName != "" && merged.SourceName == "" {
			merged.SourceName = d.SourceName
		}
		if d.ErrorCode != "" {
			merged.ErrorCode = d.ErrorCode
			merged.ErrorMessage = d.ErrorMessage
		}
	}
	return merged
}
