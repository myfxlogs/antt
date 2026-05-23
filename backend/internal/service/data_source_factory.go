package service

import (
	"context"
	"time"

	"github.com/google/uuid"
)

type MarketDataSource interface {
	GetKlines(ctx context.Context, accountID uuid.UUID, symbol, timeframe string, from, to time.Time, limit int) ([]*KlineResponse, error)
	GetSourceName() string
	IsRealtime() bool
}

type MTGatewaySource struct {
	klineService *KlineService
}

func NewMTGatewaySource(klineService *KlineService) *MTGatewaySource {
	return &MTGatewaySource{klineService: klineService}
}

func (s *MTGatewaySource) GetKlines(ctx context.Context, accountID uuid.UUID, symbol, timeframe string, from, to time.Time, limit int) ([]*KlineResponse, error) {
	userID := uuid.Nil
	req := &KlineRequest{
		AccountID: accountID.String(),
		Symbol:    symbol,
		Timeframe: timeframe,
		From:      from.Format("2006-01-02T15:04:05Z"),
		To:        to.Format("2006-01-02T15:04:05Z"),
		Count:     limit,
	}
	return s.klineService.GetKlines(ctx, userID, accountID, req)
}

func (s *MTGatewaySource) GetSourceName() string {
	return "mt_gateway"
}

func (s *MTGatewaySource) IsRealtime() bool {
	return true
}

type DataSourceFactory struct {
	sources map[string]MarketDataSource
}

func NewDataSourceFactory(klineService *KlineService) *DataSourceFactory {
	factory := &DataSourceFactory{
		sources: make(map[string]MarketDataSource),
	}
	factory.Register("mt_gateway", NewMTGatewaySource(klineService))
	return factory
}

func (f *DataSourceFactory) Register(name string, source MarketDataSource) {
	f.sources[name] = source
}

func (f *DataSourceFactory) GetSource(name string) (MarketDataSource, bool) {
	source, ok := f.sources[name]
	return source, ok
}

func (f *DataSourceFactory) GetDefaultSource() MarketDataSource {
	source, ok := f.sources["mt_gateway"]
	if !ok {
		return nil
	}
	return source
}
