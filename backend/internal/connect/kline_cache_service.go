package connect

import (
	"context"
	"errors"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/types/known/timestamppb"

	v1 "anttrader/gen/proto"
	"anttrader/internal/service"
)

type KlineCacheService struct {
	cacheService *service.KlineCacheService
}

func NewKlineCacheService(cacheService *service.KlineCacheService) *KlineCacheService {
	return &KlineCacheService{cacheService: cacheService}
}

func (s *KlineCacheService) GetKlineCacheStatus(ctx context.Context, req *connect.Request[v1.GetKlineCacheStatusRequest]) (*connect.Response[v1.KlineCacheStatus], error) {
	if s == nil || s.cacheService == nil {
		return nil, connect.NewError(connect.CodeUnavailable, errors.New("kline cache service not available"))
	}
	accountID, err := parseRequestUUID(req.Msg.GetAccountId())
	if err != nil {
		return nil, err
	}
	symbol := req.Msg.GetSymbol()
	timeframe := req.Msg.GetTimeframe()
	from := req.Msg.GetFrom()
	to := req.Msg.GetTo()

	source := "mt_gateway"
	_, meta, err := s.cacheService.Get(ctx, accountID.String(), symbol, timeframe, from, to, source)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}

	status := &v1.KlineCacheStatus{
		CacheKey:   meta.CacheKey,
		Source:     meta.Source,
		Symbol:     meta.Symbol,
		Timeframe:  meta.Timeframe,
		Hit:        meta.Hit,
		TtlSeconds: int32(meta.TTLSeconds),
		KlineCount: int32(meta.KlineCount),
	}
	if !meta.StartTime.IsZero() {
		status.StartTime = timestamppb.New(meta.StartTime.UTC())
	}
	if !meta.EndTime.IsZero() {
		status.EndTime = timestamppb.New(meta.EndTime.UTC())
	}
	if !meta.FetchedAt.IsZero() {
		status.FetchedAt = timestamppb.New(meta.FetchedAt.UTC())
	}
	if !meta.ExpiredAt.IsZero() {
		status.ExpiredAt = timestamppb.New(meta.ExpiredAt.UTC())
	}

	return connect.NewResponse(status), nil
}

func (s *KlineCacheService) InvalidateKlineCache(ctx context.Context, req *connect.Request[v1.InvalidateKlineCacheRequest]) (*connect.Response[v1.InvalidateKlineCacheResponse], error) {
	if s == nil || s.cacheService == nil {
		return nil, connect.NewError(connect.CodeUnavailable, errors.New("kline cache service not available"))
	}
	accountID, err := parseRequestUUID(req.Msg.GetAccountId())
	if err != nil {
		return nil, err
	}

	if err := s.cacheService.Invalidate(ctx, accountID.String(), req.Msg.GetSymbol(), req.Msg.GetTimeframe()); err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}

	return connect.NewResponse(&v1.InvalidateKlineCacheResponse{
		Success: true,
		Message: "K-line cache invalidated successfully",
	}), nil
}
