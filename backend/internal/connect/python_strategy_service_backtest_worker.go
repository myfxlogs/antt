package connect

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/google/uuid"

	v1 "anttrader/gen/proto"
	"anttrader/internal/service"
)

func (s *PythonStrategyService) runBacktestInBackground(userID, accountID, runID uuid.UUID, req *v1.StartBacktestRunRequest, modeStr string, fromT, toT *time.Time, dsid *uuid.UUID) {
	bgCtx, cancel := context.WithTimeout(context.Background(), 15*time.Minute)
	defer cancel()

	_ = s.backtestRun.MarkRunning(bgCtx, userID, runID)

	klines, ticks, costPtr, err := s.prepareBacktestInputs(bgCtx, userID, accountID, req, modeStr, fromT, toT, dsid)
	if err != nil {
		_ = s.backtestRun.MarkFailed(bgCtx, userID, runID, err.Error(), nil)
		return
	}

	resp, err := s.pythonSvc.RunBacktest(bgCtx, uuid.New(), req.Code, klines, ticks, req.Symbol, req.Timeframe, req.InitialCapital, costPtr, nil)
	if err != nil {
		_ = s.backtestRun.MarkFailed(bgCtx, userID, runID, err.Error(), nil)
		return
	}
	if resp == nil || !resp.Success {
		errMsg := "backtest failed"
		if resp != nil && resp.Error != "" {
			errMsg = resp.Error
		}
		_ = s.backtestRun.MarkFailed(bgCtx, userID, runID, errMsg, nil)
		return
	}

	metricsJSON := service.MarshalMetricsWithTrades(resp.Metrics, resp.Trades)
	equityJSON, _ := json.Marshal(resp.EquityCurve)
	_ = s.backtestRun.MarkSucceeded(bgCtx, userID, runID, metricsJSON, equityJSON, nil)

	// Compute regime analysis after successful backtest
	regimeAnalysis := computeRegimeAnalysis(klines, resp.Trades)
	if len(regimeAnalysis) > 0 {
		_ = s.backtestRun.UpdateRegimeAnalysis(bgCtx, userID, runID, regimeAnalysis)
	}
}

func (s *PythonStrategyService) prepareBacktestInputs(ctx context.Context, userID, accountID uuid.UUID, req *v1.StartBacktestRunRequest, modeStr string, fromT, toT *time.Time, dsid *uuid.UUID) ([]*service.KlineResponse, []service.QuoteTickPython, *service.BacktestCostModel, error) {
	if s.klineSvc == nil {
		return nil, nil, nil, errors.New("kline service not available")
	}
	var (
		klines  []*service.KlineResponse
		costPtr *service.BacktestCostModel
	)

	switch modeStr {
	case "DATASET":
		if s.datasetSvc == nil {
			return nil, nil, nil, errors.New("dataset service not available")
		}
		if dsid == nil || *dsid == uuid.Nil {
			return nil, nil, nil, errors.New("dataset_id is required")
		}
		k, err := s.datasetSvc.GetFrozenDatasetKlines(ctx, userID, *dsid, 0)
		if err != nil {
			return nil, nil, nil, err
		}
		klines = k
		if c, ok, _ := s.datasetSvc.GetFrozenDatasetCostModel(ctx, userID, *dsid); ok {
			costPtr = c
		}

	case "KLINE_RANGE":
		if fromT == nil || toT == nil {
			return nil, nil, nil, errors.New("from/to are required")
		}
		fromUTC := fromT.UTC()
		toUTC := toT.UTC()
		nowUTC := time.Now().UTC()
		if toUTC.After(nowUTC) {
			toUTC = nowUTC
		}
		if !fromUTC.Before(toUTC) {
			return nil, nil, nil, errors.New("from must be < to (after normalization)")
		}
		// Estimate bars in [from,to) and cap.
		tfMin := timeframeToMinutes(req.Timeframe)
		if tfMin <= 0 {
			tfMin = 60
		}
		durMin := int(toUTC.Sub(fromUTC).Minutes())
		estBars := durMin/tfMin + 50
		if estBars < 200 {
			estBars = 200
		}
		if estBars > 20000 {
			estBars = 20000
		}

		k, err := s.klineSvc.GetKlines(ctx, userID, accountID, &service.KlineRequest{
			AccountID: req.AccountId,
			Symbol:    req.Symbol,
			Timeframe: req.Timeframe,
			From:      fromUTC.Format(time.RFC3339),
			To:        toUTC.Format(time.RFC3339),
			Count:     estBars,
		})
		if err != nil {
			return nil, nil, nil, err
		}
		if len(k) == 0 {
			return nil, nil, nil, errors.New("no kline data returned for the given range")
		}
		klines = k

	default:
		return nil, nil, nil, errors.New("unknown mode")
	}

	// Best-effort tick dataset replay.
	var ticks []service.QuoteTickPython
	if s.tickDataset != nil {
		fromTick, toTick := time.Now().Add(-24*time.Hour), time.Now()
		if fromT != nil {
			fromTick = fromT.UTC()
		}
		if toT != nil {
			toTick = toT.UTC()
		}
		dsid, err := s.tickDataset.CreateFrozenTickDatasetFromRedis(ctx, userID, accountID, req.Symbol, fromTick, toTick, 200000)
		if err == nil && dsid != uuid.Nil {
			rows, rerr := s.tickDataset.GetFrozenTickDatasetTicks(ctx, userID, dsid, 200000)
			if rerr == nil {
				ticks = make([]service.QuoteTickPython, 0, len(rows))
				for _, r := range rows {
					if r == nil {
						continue
					}
					ticks = append(ticks, service.QuoteTickPython{Time: r.Time, Bid: r.Bid, Ask: r.Ask, Symbol: req.Symbol})
				}
			}
		}
	}

	if costPtr == nil {
		cost := service.ResolveBacktestCostModel(ctx, s.dynamicCfg)
		costPtr = &cost
	}

	return klines, ticks, costPtr, nil
}
