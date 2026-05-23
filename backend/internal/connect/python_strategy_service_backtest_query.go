package connect

import (
	"context"
	"encoding/json"
	"errors"
	"strings"

	"connectrpc.com/connect"
	"github.com/google/uuid"

	v1 "anttrader/gen/proto"
	"anttrader/internal/interceptor"
	"anttrader/internal/service"
)

func (s *PythonStrategyService) GetBacktestRun(ctx context.Context, req *connect.Request[v1.GetBacktestRunRequest]) (*connect.Response[v1.GetBacktestRunResponse], error) {
	if err := interceptor.RequireScopes(ctx, interceptor.ScopeStrategyRun); err != nil {
		return nil, err
	}
	if s == nil || s.backtestRun == nil {
		return nil, connect.NewError(connect.CodeUnavailable, errors.New("backtest run service not available"))
	}
	userID, err := getUserIDFromContext(ctx)
	if err != nil {
		return nil, err
	}
	id, err := uuid.Parse(req.Msg.RunId)
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	}

	run, err := s.backtestRun.Get(ctx, userID, id)
	if err != nil {
		return nil, err
	}

	protoRun := toProtoBacktestRun(run)
	metrics := &v1.BacktestMetrics{}
	var mp service.BacktestMetricsPython
	if len(run.Metrics) > 0 {
		_ = json.Unmarshal(run.Metrics, &mp)
		metrics = &v1.BacktestMetrics{
			TotalReturn:   mp.TotalReturn,
			AnnualReturn:  mp.AnnualReturn,
			MaxDrawdown:   mp.MaxDrawdown,
			SharpeRatio:   mp.SharpeRatio,
			WinRate:       mp.WinRate,
			ProfitFactor:  mp.ProfitFactor,
			TotalTrades:   int32(mp.TotalTrades),
			WinningTrades: int32(mp.WinningTrades),
			LosingTrades:  int32(mp.LosingTrades),
			AverageProfit: mp.AverageProfit,
			AverageLoss:   mp.AverageLoss,
		}
	}

	var equity []float64
	_ = json.Unmarshal(run.EquityCurve, &equity)

	resp := &v1.GetBacktestRunResponse{
		Run:         protoRun,
		Metrics:     metrics,
		EquityCurve: equity,
	}
	if run.DatasetID != nil {
		d := run.DatasetID.String()
		resp.DatasetId = &d
	}
	// Sprint B: Deserialize and expose IS/OOS split metrics.
	if len(run.SplitMetricsJSON) > 0 && string(run.SplitMetricsJSON) != "null" {
		sp := &v1.BacktestSplitMetrics{}
		if err := json.Unmarshal(run.SplitMetricsJSON, sp); err == nil {
			resp.SplitMetrics = sp
		}
	}
	return connect.NewResponse(resp), nil
}

func (s *PythonStrategyService) ListBacktestRuns(ctx context.Context, req *connect.Request[v1.ListBacktestRunsRequest]) (*connect.Response[v1.ListBacktestRunsResponse], error) {
	if err := interceptor.RequireScopes(ctx, interceptor.ScopeStrategyRun); err != nil {
		return nil, err
	}
	if s == nil || s.backtestRun == nil {
		return nil, connect.NewError(connect.CodeUnavailable, errors.New("backtest run service not available"))
	}
	userID, err := getUserIDFromContext(ctx)
	if err != nil {
		return nil, err
	}

	var accountID *uuid.UUID
	if req.Msg.GetAccountId() != "" {
		id, perr := uuid.Parse(req.Msg.GetAccountId())
		if perr != nil {
			return nil, connect.NewError(connect.CodeInvalidArgument, perr)
		}
		accountID = &id
	}

	items, err := s.backtestRun.List(ctx, userID, accountID, int(req.Msg.Limit), int(req.Msg.Offset))
	if err != nil {
		es := err.Error()
		if strings.Contains(es, "relation \"backtest_runs\" does not exist") || strings.Contains(es, "column \"") {
			return nil, connect.NewError(connect.CodeFailedPrecondition, errors.New("errors.migration.backtest_runs_missing"))
		}
		return nil, err
	}

	runs := make([]*v1.BacktestRun, 0, len(items))
	for _, it := range items {
		if it == nil {
			continue
		}
		runs = append(runs, toProtoBacktestRun(it))
	}
	return connect.NewResponse(&v1.ListBacktestRunsResponse{Runs: runs}), nil
}
