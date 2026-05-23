package research

import (
	"context"
)

// ── MTGatewaySource — kline data from MT4/MT5 broker gateway ──

// MTKlineFetcher bridges to the container's KlineService for MT gateway fetches.
// The server adapter implements this by calling service.KlineService.GetKlines
// (which includes account verification, MT dispatch, and auto-save to DB).
type MTKlineFetcher interface {
	FetchFromGateway(ctx context.Context, req *KlineFetchRequest) ([]*KlineBar, error)
}

// mtGatewaySource implements MarketDataSource for MT broker gateways.
type mtGatewaySource struct {
	fetcher MTKlineFetcher
}

// NewMTGatewaySource creates a MarketDataSource backed by MT4/MT5 gateway.
func NewMTGatewaySource(fetcher MTKlineFetcher) MarketDataSource {
	return &mtGatewaySource{fetcher: fetcher}
}

func (s *mtGatewaySource) Name() string              { return "mt_gateway" }
func (s *mtGatewaySource) Kind() MarketDataSourceKind { return MarketDataSourceKindMTGateway }

func (s *mtGatewaySource) FetchKlines(ctx context.Context, req *KlineFetchRequest) (*KlineFetchResult, error) {
	diag := KlineFetchDiagnostics{
		AccountID:       req.AccountID,
		Symbol:          req.Symbol,
		Timeframe:       req.Timeframe,
		RequestedFrom:   req.From,
		RequestedTo:     req.To,
		RemoteAttempted: true,
		SourceName:      "mt_gateway",
	}
	bars, err := s.fetcher.FetchFromGateway(ctx, req)
	if err != nil {
		diag.ErrorCode = "mt_gateway_failed"
		diag.ErrorMessage = err.Error()
		return &KlineFetchResult{Diagnostics: diag}, err
	}
	diag.RemoteRows = len(bars)
	return &KlineFetchResult{
		Bars:        bars,
		Source:      "mt_gateway",
		SourceKind:  MarketDataSourceKindMTGateway,
		Diagnostics: diag,
	}, nil
}
