package service

import (
	"context"
	"encoding/json"
	"errors"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"anttrader/internal/repository"
	"anttrader/pkg/logger"
)

func runStrategyCode(run *repository.BacktestRun) string {
	if run == nil || run.StrategyCode == nil {
		return ""
	}
	return strings.TrimSpace(*run.StrategyCode)
}

func runExplainSnapExt(run *repository.BacktestRun) *repository.BacktestRunExplainExt {
	if run == nil {
		return nil
	}
	return &repository.BacktestRunExplainExt{
		ParameterSnapshotJSON: SnapshotParameterJSON(run),
		StrategyMetadataJSON:  SnapshotStrategyMetadataFromCode(runStrategyCode(run)),
	}
}

func runExplainSnapExtWithPython(ctx context.Context, run *repository.BacktestRun, py *PythonStrategyService) *repository.BacktestRunExplainExt {
	if run == nil {
		return nil
	}
	return &repository.BacktestRunExplainExt{
		ParameterSnapshotJSON: SnapshotParameterJSON(run),
		StrategyMetadataJSON:  enrichedStrategyMetadata(ctx, py, runStrategyCode(run)),
	}
}

type BacktestRunWorker struct {
	backtestRun *BacktestRunService
	pythonSvc   *PythonStrategyService
	klineSvc    *KlineService
	dynamicCfg  *DynamicConfigService
	datasetSvc  *BacktestDatasetService
	tickDataset *TickDatasetService

	pollInterval  time.Duration
	leaseDuration time.Duration
}

func NewBacktestRunWorker(backtestRun *BacktestRunService, pythonSvc *PythonStrategyService, klineSvc *KlineService, dynamicCfg *DynamicConfigService, datasetSvc *BacktestDatasetService, tickDataset *TickDatasetService) *BacktestRunWorker {
	return &BacktestRunWorker{
		backtestRun:   backtestRun,
		pythonSvc:     pythonSvc,
		klineSvc:      klineSvc,
		dynamicCfg:    dynamicCfg,
		datasetSvc:    datasetSvc,
		tickDataset:   tickDataset,
		pollInterval:  1 * time.Second,
		leaseDuration: 45 * time.Second,
	}
}

func timeframeToMinutes(tf string) int {
	tf = strings.ToUpper(strings.TrimSpace(tf))
	if tf == "" {
		return 60
	}
	unit := tf[len(tf)-1:]
	numStr := tf[:len(tf)-1]
	n, err := strconv.Atoi(numStr)
	if err != nil || n <= 0 {
		return 60
	}
	switch unit {
	case "M":
		return n
	case "H":
		return n * 60
	case "D":
		return n * 60 * 24
	default:
		return 60
	}
}

func (w *BacktestRunWorker) Start(ctx context.Context) error {
	if w == nil || w.backtestRun == nil {
		return errors.New("backtest run worker not initialized")
	}
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		leaseUntil := time.Now().Add(w.leaseDuration)
		run, err := w.backtestRun.ClaimNextForWork(ctx, leaseUntil)
		if err != nil {
			logger.Warn("backtest-run-worker: claim failed", zap.Error(err))
			// If DB is temporarily unavailable, avoid tight-loop.
			t := time.NewTimer(w.pollInterval)
			select {
			case <-ctx.Done():
				t.Stop()
				return ctx.Err()
			case <-t.C:
			}
			continue
		}
		if run == nil {
			t := time.NewTimer(w.pollInterval)
			select {
			case <-ctx.Done():
				t.Stop()
				return ctx.Err()
			case <-t.C:
			}
			continue
		}

		_ = w.executeOne(ctx, run)
	}
}

func (w *BacktestRunWorker) ExecuteOne(ctx context.Context, run *repository.BacktestRun) error {
	return w.executeOne(ctx, run)
}

func (w *BacktestRunWorker) executeOne(ctx context.Context, run *repository.BacktestRun) error {
	if run == nil {
		return nil
	}
	userID := run.UserID
	runID := run.ID

	execCtx, cancel := context.WithTimeout(ctx, 15*time.Minute)
	defer cancel()

	leaseTicker := time.NewTicker(15 * time.Second)
	defer leaseTicker.Stop()

	// Fast-path: cancel requested before we start heavy work.
	_, cancelAt, sErr := w.backtestRun.GetStatusAndCancelRequestedAt(execCtx, userID, runID)
	if sErr == nil && cancelAt != nil {
		return w.backtestRun.MarkCanceled(execCtx, userID, runID, "canceled")
	}

	doneCh := make(chan error, 1)
	go func() {
		doneCh <- w.runBacktest(execCtx, run)
	}()

	for {
		select {
		case <-execCtx.Done():
			_ = w.backtestRun.MarkFailed(context.Background(), userID, runID, execCtx.Err().Error(), nil)
			return execCtx.Err()
		case err := <-doneCh:
			return err
		case <-leaseTicker.C:
			_ = w.backtestRun.ExtendLease(context.Background(), userID, runID, time.Now().Add(w.leaseDuration))
			_, cancelAt, err := w.backtestRun.GetStatusAndCancelRequestedAt(context.Background(), userID, runID)
			if err == nil && cancelAt != nil {
				cancel()
			}
		}
	}
}

func (w *BacktestRunWorker) runBacktest(ctx context.Context, run *repository.BacktestRun) error {
	if w.pythonSvc == nil {
		_ = w.backtestRun.MarkFailed(ctx, run.UserID, run.ID, "python service not available", runExplainSnapExt(run))
		return nil
	}
	if w.klineSvc == nil {
		_ = w.backtestRun.MarkFailed(ctx, run.UserID, run.ID, "kline service not available", runExplainSnapExtWithPython(ctx, run, w.pythonSvc))
		return nil
	}
	if run.StrategyCode == nil || *run.StrategyCode == "" {
		_ = w.backtestRun.MarkFailed(ctx, run.UserID, run.ID, "strategy code not found", runExplainSnapExt(run))
		return nil
	}
	if run.InitialCapital == nil || *run.InitialCapital <= 0 {
		_ = w.backtestRun.MarkFailed(ctx, run.UserID, run.ID, "initial capital invalid", runExplainSnapExt(run))
		return nil
	}

	// Prepare inputs.
	klines, ticks, costPtr, extraKlines, prepErr := w.prepareBacktestInputs(ctx, run)
	if prepErr != nil {
		_ = w.backtestRun.MarkFailed(ctx, run.UserID, run.ID, prepErr.Error(), runExplainSnapExtWithPython(ctx, run, w.pythonSvc))
		return nil
	}

	resp, err := w.pythonSvc.RunBacktest(ctx, uuid.New(), *run.StrategyCode, klines, ticks, run.Symbol, run.Timeframe, *run.InitialCapital, costPtr, extraKlines)
	if err != nil {
		if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
			_, cancelAt, sErr := w.backtestRun.GetStatusAndCancelRequestedAt(context.Background(), run.UserID, run.ID)
			if sErr == nil && cancelAt != nil {
				_ = w.backtestRun.MarkCanceled(context.Background(), run.UserID, run.ID, "canceled")
				return nil
			}
		}
		_ = w.backtestRun.MarkFailed(ctx, run.UserID, run.ID, err.Error(), runExplainSnapExt(run))
		return nil
	}
	if resp == nil || !resp.Success {
		errMsg := "backtest failed"
		if resp != nil && resp.Error != "" {
			errMsg = resp.Error
		}
		_ = w.backtestRun.MarkFailed(ctx, run.UserID, run.ID, errMsg, runExplainSnapExt(run))
		return nil
	}

	metricsJSON := MarshalMetricsWithTrades(resp.Metrics, resp.Trades)
	equityJSON, _ := json.Marshal(resp.EquityCurve)

	paramJSON := SnapshotParameterJSON(run)
	metaJSON := enrichedStrategyMetadata(ctx, w.pythonSvc, *run.StrategyCode)
	marketJSON := SnapshotMarketWindowJSON(run, klines)
	costJSON := MarshalCostModelSnapshot(costPtr)
	riskJSON := MarshalRiskAssessmentWire(resp.RiskAssessment)
	engine := ResolveEngineVersion()
	repro := ComputeReproducibilityKey(run.StrategyCodeHash, paramJSON, marketJSON, costJSON, engine)
	none := FailureCategoryNone
	splitJSON := computeISOSSplitMetrics(run, resp.EquityCurve, resp.Trades)
	ext := &repository.BacktestRunExplainExt{
		CostModelSnapshot:        costJSON,
		EngineVersion:            &engine,
		StrategyMetadataJSON:     metaJSON,
		ParameterSnapshotJSON:    paramJSON,
		MarketWindowSnapshotJSON: marketJSON,
		RiskAssessmentJSON:       riskJSON,
		ReproducibilityKey:       &repro,
		FailureCategory:          &none,
		SplitMetricsJSON:         splitJSON,
	}
	_ = w.backtestRun.MarkSucceeded(ctx, run.UserID, run.ID, metricsJSON, equityJSON, ext)
	return nil
}

// enrichedStrategyMetadata tries to get rich metadata from Python extract-metadata API,
// falling back to code-comment parsing. (Sprint A: unified StrategyMetadata).
func enrichedStrategyMetadata(ctx context.Context, py *PythonStrategyService, code string) []byte {
	if py != nil {
		if m, err := py.ExtractStrategyMetadata(ctx, code); err == nil && m != nil {
			if b, err := json.Marshal(m); err == nil && len(b) > 0 {
				return b
			}
		}
	}
	return SnapshotStrategyMetadataFromCode(code)
}

// computeISOSSplitMetrics computes simplified IS/OOS split metrics from the equity curve
// and trades. Uses the run's OOSSplitRatio to divide the full window.
// (Sprint B: 样本内/外评估 — simplified first version).
func computeISOSSplitMetrics(run *repository.BacktestRun, equityCurve []float64, trades []BacktestTradePython) []byte {
	if run == nil || run.OOSSplitRatio <= 0 || run.OOSSplitRatio >= 1 || len(equityCurve) == 0 {
		return nil
	}
	if run.FromTs == nil || run.ToTs == nil {
		return nil
	}

	splitRatio := run.OOSSplitRatio
	fromTs := run.FromTs.UTC()
	toTs := run.ToTs.UTC()
	dur := toTs.Sub(fromTs)
	splitTs := toTs.Add(-time.Duration(float64(dur) * splitRatio))

	// Split equity curve at the approximate split index.
	splitIdx := int(float64(len(equityCurve)) * (1 - splitRatio))
	if splitIdx < 1 {
		splitIdx = 1
	}
	if splitIdx >= len(equityCurve) {
		splitIdx = len(equityCurve) - 1
	}

	isEquity := equityCurve[:splitIdx]
	oosEquity := equityCurve[splitIdx:]

	// Split trades by open time.
	var isTrades, oosTrades []BacktestTradePython
	for _, t := range trades {
		ot := time.UnixMilli(t.OpenTs)
		if ot.Before(splitTs) {
			isTrades = append(isTrades, t)
		} else {
			oosTrades = append(oosTrades, t)
		}
	}

	isMetrics := computeSubsetMetrics(isEquity, isTrades)
	oosMetrics := computeSubsetMetrics(oosEquity, oosTrades)

	result := map[string]interface{}{
		"oos_split_ratio": splitRatio,
		"is_from":         fromTs.Format(time.RFC3339),
		"is_to":           splitTs.Format(time.RFC3339),
		"oos_from":        splitTs.Format(time.RFC3339),
		"oos_to":          toTs.Format(time.RFC3339),
		"in_sample":       isMetrics,
		"out_of_sample":   oosMetrics,
	}
	b, _ := json.Marshal(result)
	return b
}

// computeSubsetMetrics computes basic backtest metrics from an equity curve subset and trades.
func computeSubsetMetrics(equity []float64, trades []BacktestTradePython) map[string]interface{} {
	m := map[string]interface{}{
		"total_return":   0.0,
		"annual_return":  0.0,
		"max_drawdown":   0.0,
		"sharpe_ratio":   0.0,
		"win_rate":       0.0,
		"profit_factor":  0.0,
		"total_trades":   len(trades),
		"winning_trades": 0,
		"losing_trades":  0,
		"average_profit": 0.0,
		"average_loss":   0.0,
	}
	if len(equity) < 2 {
		return m
	}
	// Total return
	startEq := equity[0]
	if startEq > 0 {
		m["total_return"] = (equity[len(equity)-1] - startEq) / startEq
	}
	// Max drawdown
	peak := equity[0]
	maxDD := 0.0
	for _, e := range equity {
		if e > peak {
			peak = e
		}
		dd := (peak - e) / peak
		if dd > maxDD {
			maxDD = dd
		}
	}
	m["max_drawdown"] = maxDD
	// Win rate & profit factor from trades
	if len(trades) > 0 {
		wins := 0
		losses := 0
		grossProfit := 0.0
		grossLoss := 0.0
		for _, t := range trades {
			if t.PnL > 0 {
				wins++
				grossProfit += t.PnL
			} else {
				losses++
				grossLoss += -t.PnL
			}
		}
		m["winning_trades"] = wins
		m["losing_trades"] = losses
		if len(trades) > 0 {
			m["win_rate"] = float64(wins) / float64(len(trades))
		}
		if grossLoss > 0 {
			m["profit_factor"] = grossProfit / grossLoss
		}
		// Average profit/loss
		if wins > 0 {
			m["average_profit"] = grossProfit / float64(wins)
		}
		if losses > 0 {
			m["average_loss"] = grossLoss / float64(losses)
		}
	}
	// Sharpe (simplified: assume zero risk-free rate, use per-bar returns)
	if len(equity) > 1 {
		returns := make([]float64, 0, len(equity)-1)
		for i := 1; i < len(equity); i++ {
			if equity[i-1] > 0 {
				returns = append(returns, equity[i]/equity[i-1]-1)
			}
		}
		if len(returns) > 1 {
			mean := 0.0
			for _, r := range returns {
				mean += r
			}
			mean /= float64(len(returns))
			variance := 0.0
			for _, r := range returns {
				d := r - mean
				variance += d * d
			}
			variance /= float64(len(returns) - 1)
			if variance > 0 {
				m["sharpe_ratio"] = mean / sqrt(variance)
			}
		}
	}
	return m
}

func sqrt(x float64) float64 {
	if x <= 0 {
		return 0
	}
	z := x
	for i := 0; i < 20; i++ {
		z = (z + x/z) / 2
	}
	return z
}

func (w *BacktestRunWorker) prepareBacktestInputs(ctx context.Context, run *repository.BacktestRun) ([]*KlineResponse, []QuoteTickPython, *BacktestCostModel, map[string][]*KlineResponse, error) {
	var (
		klines      []*KlineResponse
		ticks       []QuoteTickPython
		costPtr     *BacktestCostModel
		extraKlines map[string][]*KlineResponse
	)

	switch run.Mode {
	case "DATASET":
		if w.datasetSvc == nil {
			return nil, nil, nil, nil, errors.New("dataset service not available")
		}
		if run.DatasetID == nil || *run.DatasetID == uuid.Nil {
			return nil, nil, nil, nil, errors.New("dataset_id is required")
		}
		k, err := w.datasetSvc.GetFrozenDatasetKlines(ctx, run.UserID, *run.DatasetID, 0)
		if err != nil {
			return nil, nil, nil, nil, err
		}
		klines = k
		if c, ok, _ := w.datasetSvc.GetFrozenDatasetCostModel(ctx, run.UserID, *run.DatasetID); ok {
			costPtr = c
		}
		// DATASET mode does not currently carry extra-symbol klines; secondary
		// symbols are ignored in this mode. (Future work: extend datasets to
		// snapshot multi-symbol bars alongside the primary.)

	case "KLINE_RANGE":
		if run.FromTs == nil || run.ToTs == nil {
			return nil, nil, nil, nil, errors.New("from/to are required")
		}
		fromUTC := run.FromTs.UTC()
		toUTC := run.ToTs.UTC()
		nowUTC := time.Now().UTC()
		if toUTC.After(nowUTC) {
			toUTC = nowUTC
		}
		if !fromUTC.Before(toUTC) {
			return nil, nil, nil, nil, errors.New("from must be < to (after normalization)")
		}

		tfMin := timeframeToMinutes(run.Timeframe)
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

		k, err := w.klineSvc.GetKlines(ctx, run.UserID, run.AccountID, &KlineRequest{
			AccountID: run.AccountID.String(),
			Symbol:    run.Symbol,
			Timeframe: run.Timeframe,
			From:      fromUTC.Format(time.RFC3339),
			To:        toUTC.Format(time.RFC3339),
			Count:     estBars,
		})
		if err != nil {
			return nil, nil, nil, nil, err
		}
		if len(k) == 0 {
			return nil, nil, nil, nil, errors.New("no kline data returned for the given range")
		}
		klines = k

		// Phase B2: fetch secondary symbols' klines over the same range. Each
		// missing / empty secondary symbol is silently skipped; the Python
		// engine treats an empty map as "single-symbol mode". We don't fail
		// the whole run when a single extra symbol has no data \u2014 the strategy
		// can detect that via the zero-length ndarray in ``closes_by_symbol``.
		for _, sym := range run.ExtraSymbols {
			if sym == "" || sym == run.Symbol {
				continue
			}
			ek, eerr := w.klineSvc.GetKlines(ctx, run.UserID, run.AccountID, &KlineRequest{
				AccountID: run.AccountID.String(),
				Symbol:    sym,
				Timeframe: run.Timeframe,
				From:      fromUTC.Format(time.RFC3339),
				To:        toUTC.Format(time.RFC3339),
				Count:     estBars,
			})
			if eerr != nil {
				logger.Warn("backtest-run-worker: extra-symbol klines fetch failed",
					zap.String("symbol", sym), zap.Error(eerr))
				continue
			}
			if len(ek) == 0 {
				logger.Warn("backtest-run-worker: extra-symbol returned no klines",
					zap.String("symbol", sym))
				continue
			}
			if extraKlines == nil {
				extraKlines = make(map[string][]*KlineResponse, len(run.ExtraSymbols))
			}
			extraKlines[sym] = ek
		}

	default:
		return nil, nil, nil, nil, errors.New("unknown mode")
	}

	if w.tickDataset != nil {
		fromTick, toTick := time.Now().Add(-24*time.Hour), time.Now()
		if run.FromTs != nil {
			fromTick = run.FromTs.UTC()
		}
		if run.ToTs != nil {
			toTick = run.ToTs.UTC()
		}
		dsid, err := w.tickDataset.CreateFrozenTickDatasetFromRedis(ctx, run.UserID, run.AccountID, run.Symbol, fromTick, toTick, 200000)
		if err == nil && dsid != uuid.Nil {
			rows, rerr := w.tickDataset.GetFrozenTickDatasetTicks(ctx, run.UserID, dsid, 200000)
			if rerr == nil {
				ticks = make([]QuoteTickPython, 0, len(rows))
				for _, r := range rows {
					if r == nil {
						continue
					}
					ticks = append(ticks, QuoteTickPython{Time: r.Time, Bid: r.Bid, Ask: r.Ask, Symbol: run.Symbol})
				}
			}
		}
	}

	if costPtr == nil {
		cost := ResolveBacktestCostModel(ctx, w.dynamicCfg)
		costPtr = &cost
	}

	return klines, ticks, costPtr, extraKlines, nil
}
