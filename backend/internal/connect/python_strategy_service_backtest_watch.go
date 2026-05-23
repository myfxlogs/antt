package connect

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"connectrpc.com/connect"
	"github.com/google/uuid"

	v1 "anttrader/gen/proto"
	"anttrader/internal/interceptor"
	"anttrader/internal/service"
)

func (s *PythonStrategyService) WatchBacktestRun(ctx context.Context, req *connect.Request[v1.WatchBacktestRunRequest], stream *connect.ServerStream[v1.BacktestRunUpdate]) error {
	if err := interceptor.RequireScopes(ctx, interceptor.ScopeStrategyRun); err != nil {
		return err
	}
	if s == nil || s.backtestRun == nil {
		return connect.NewError(connect.CodeUnavailable, errors.New("backtest run service not available"))
	}
	userID, err := getUserIDFromContext(ctx)
	if err != nil {
		return err
	}
	id, err := uuid.Parse(req.Msg.RunId)
	if err != nil {
		return connect.NewError(connect.CodeInvalidArgument, err)
	}

	var lastSig string
	for {
		select {
		case <-ctx.Done():
			return nil
		default:
		}

		run, err := s.backtestRun.Get(ctx, userID, id)
		if err != nil {
			return err
		}
		protoRun := toProtoBacktestRun(run)
		metrics := &v1.BacktestMetrics{}
		var mp service.BacktestMetricsPython
		if run != nil && len(run.Metrics) > 0 {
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
		if run != nil {
			_ = json.Unmarshal(run.EquityCurve, &equity)
		}

		sig := ""
		if protoRun != nil {
			sig = fmt.Sprintf("%s|%s|%s|%v|%v|%d|%d", protoRun.Id, protoRun.Status.String(), protoRun.Error, protoRun.StartedAt, protoRun.FinishedAt, len(run.Metrics), len(run.EquityCurve))
		}
		if sig != lastSig {
			update := &v1.BacktestRunUpdate{Run: protoRun, Metrics: metrics, EquityCurve: equity}
			// Sprint B: Include IS/OOS split metrics in streaming updates.
			if run != nil && len(run.SplitMetricsJSON) > 0 && string(run.SplitMetricsJSON) != "null" {
				sp := &v1.BacktestSplitMetrics{}
				if err := json.Unmarshal(run.SplitMetricsJSON, sp); err == nil {
					update.SplitMetrics = sp
				}
			}
			if err := stream.Send(update); err != nil {
				return err
			}
			lastSig = sig
		}

		if protoRun != nil {
			s := protoRun.Status
			if s == v1.BacktestRunStatus_BACKTEST_RUN_STATUS_SUCCEEDED || s == v1.BacktestRunStatus_BACKTEST_RUN_STATUS_FAILED || s == v1.BacktestRunStatus_BACKTEST_RUN_STATUS_CANCELED {
				return nil
			}
		}

		t := time.NewTimer(1 * time.Second)
		select {
		case <-ctx.Done():
			t.Stop()
			return nil
		case <-t.C:
		}
	}
}
