package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"anttrader/internal/repository"
	"anttrader/pkg/logger"
)

// StrategyExperimentWorker runs queued strategy experiments: expand parameter space,
// run one backtest per candidate via BacktestRunService + existing backtest worker, score from metrics.
type StrategyExperimentWorker struct {
	expRepo     *repository.StrategyExperimentRepository
	jobRepo     *repository.JobRepository
	backtestSvc *BacktestRunService
	tplSvc      *StrategyTemplateService
	regimeDet   *ExperimentRegimeDetector

	pollInterval time.Duration
}

func NewStrategyExperimentWorker(
	expRepo *repository.StrategyExperimentRepository,
	jobRepo *repository.JobRepository,
	backtestSvc *BacktestRunService,
	tplSvc *StrategyTemplateService,
	regimeDet *ExperimentRegimeDetector,
) *StrategyExperimentWorker {
	return &StrategyExperimentWorker{
		expRepo:      expRepo,
		jobRepo:      jobRepo,
		backtestSvc:  backtestSvc,
		tplSvc:       tplSvc,
		regimeDet:    regimeDet,
		pollInterval: 2 * time.Second,
	}
}

func (w *StrategyExperimentWorker) Start(ctx context.Context) error {
	if w == nil || w.expRepo == nil || w.jobRepo == nil || w.backtestSvc == nil || w.tplSvc == nil {
		return errors.New("strategy experiment worker not initialized")
	}
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}
		exp, err := w.expRepo.ClaimNextQueuedExperiment(ctx)
		if err != nil {
			logger.Warn("strategy-experiment-worker: claim failed", zap.Error(err))
			w.sleep(ctx)
			continue
		}
		if exp == nil {
			w.sleep(ctx)
			continue
		}
		execCtx, cancel := context.WithTimeout(ctx, 90*time.Minute)
		runErr := w.runExperiment(execCtx, exp)
		cancel()
		if runErr != nil {
			logger.Warn("strategy-experiment-worker: run failed", zap.Error(runErr), zap.String("experiment_id", exp.ID.String()))
		}
	}
}

func (w *StrategyExperimentWorker) sleep(ctx context.Context) {
	t := time.NewTimer(800 * time.Millisecond)
	select {
	case <-ctx.Done():
		t.Stop()
	case <-t.C:
	}
}

func (w *StrategyExperimentWorker) runExperiment(ctx context.Context, exp *repository.StrategyExperiment) error {
	if exp.AccountID == nil || *exp.AccountID == uuid.Nil {
		w.failExperiment(ctx, exp, "missing account_id for experiment backtests")
		return errors.New("missing account")
	}
	symbol := strings.TrimSpace(exp.Symbol)
	tf := strings.TrimSpace(exp.Timeframe)
	if symbol == "" || tf == "" {
		w.failExperiment(ctx, exp, "missing symbol or timeframe")
		return errors.New("missing symbol/timeframe")
	}
	if exp.BaseTemplateID == nil {
		w.failExperiment(ctx, exp, "missing base_template_id")
		return errors.New("missing template")
	}

	tpl, err := w.tplSvc.GetTemplate(ctx, *exp.BaseTemplateID)
	if err != nil {
		w.failExperiment(ctx, exp, fmt.Sprintf("load template: %v", err))
		return err
	}
	if tpl == nil {
		w.failExperiment(ctx, exp, "template not found")
		return errors.New("template not found")
	}

	space := map[string]any{}
	if len(exp.ParameterSpace) > 0 {
		_ = json.Unmarshal(exp.ParameterSpace, &space)
	}
	combos := ExpandParameterSpaceForExperiment(space, exp.MaxCandidates, exp.SearchMethod)
	if len(combos) == 0 {
		combos = []map[string]any{{}}
	}
	total := len(combos)
	if exp.JobID != nil {
		expandPayload, _ := json.Marshal(map[string]any{
			"payload_schema_version": 1,
			"phase":                  "expand_space",
			"candidate_total":        total,
			"objective":              strings.TrimSpace(exp.Objective),
			"search_method":          exp.SearchMethod,
		})
		_ = w.jobRepo.UpdateJobProgress(ctx, *exp.JobID, "running", "expand_space", 0.05, "")
		_ = w.jobRepo.AddEvent(ctx, &repository.JobEvent{
			JobID:    *exp.JobID,
			Type:     "progress",
			Status:   "running",
			Progress: 0.05,
			Stage:    "expand_space",
			Message:  "expanded parameter space",
			Payload:  expandPayload,
		})
	}

	now := time.Now().UTC()
	rangeDays := exp.RangeDays
	if rangeDays <= 0 || rangeDays > 3650 {
		rangeDays = 90
	}
	from := now.Add(-time.Duration(rangeDays) * 24 * time.Hour)
	to := now

	regimeOutcome := w.runRegimePhase(ctx, exp, symbol, tf, from, to)

	if exp.JobID != nil {
		enqueuePayload, _ := json.Marshal(map[string]any{
			"payload_schema_version": 1,
			"phase":                  "candidate_enqueue",
			"candidate_total":        total,
		})
		_ = w.jobRepo.UpdateJobProgress(ctx, *exp.JobID, "running", "candidate_enqueue", 0.12, "")
		_ = w.jobRepo.AddEvent(ctx, &repository.JobEvent{
			JobID:    *exp.JobID,
			Type:     "progress",
			Status:   "running",
			Progress: 0.12,
			Stage:    "candidate_enqueue",
			Message:  fmt.Sprintf("queued %d candidate backtests", total),
			Payload:  enqueuePayload,
		})
	}

	baseCode := strings.TrimSpace(tpl.Code)
	candidates := make([]repository.StrategyExperimentCandidate, 0, len(combos))

	for i, params := range combos {
		if err := ctx.Err(); err != nil {
			w.failExperiment(ctx, exp, err.Error())
			return err
		}
		st, sErr := w.expRepo.GetStatus(ctx, exp.ID)
		if sErr == nil && strings.EqualFold(strings.TrimSpace(st), "CANCELLED") {
			w.cancelExperimentJob(ctx, exp, "experiment cancelled")
			return nil
		}

		code, cerr := BuildExperimentPythonCode(baseCode, mustJSONParams(params))
		if cerr != nil {
			logger.Warn("strategy-experiment-worker: inject params", zap.Error(cerr))
			code = InjectPythonParameters(baseCode, params)
		}

		capital := exp.InitialCapital
		if capital <= 0 {
			capital = 10000
		}

		tid := *exp.BaseTemplateID
		runID, perr := w.backtestSvc.CreatePending(ctx, &CreateBacktestRunRequest{
			UserID:         exp.UserID,
			AccountID:      *exp.AccountID,
			Symbol:         symbol,
			Timeframe:      tf,
			Mode:           "KLINE_RANGE",
			FromTs:         &from,
			ToTs:           &to,
			StrategyCode:   code,
			InitialCapital: capital,
			TemplateID:     &tid,
		})
		if perr != nil {
			logger.Warn("strategy-experiment-worker: create pending backtest", zap.Error(perr))
			candidates = append(candidates, failedCandidate(exp.ID, params, nil, fmt.Sprintf("enqueue backtest: %v", perr)))
			prog := candidateProgressFraction(i, total)
			w.emitProgressPayload(ctx, exp, prog, "candidate_running", perr.Error(), map[string]any{
				"candidate_index": i + 1,
				"candidate_total": total,
				"error":           perr.Error(),
			})
			w.emitProgressPayload(ctx, exp, prog+0.01, "candidate_scored", "candidate failed before backtest", map[string]any{
				"candidate_index": i + 1,
				"candidate_total": total,
				"score":           0.0,
			})
			continue
		}

		progRun := candidateProgressFraction(i, total)
		w.emitProgressPayload(ctx, exp, progRun, "candidate_running", fmt.Sprintf("candidate %d/%d run=%s", i+1, total, runID.String()), map[string]any{
			"candidate_index": i + 1,
			"candidate_total": total,
			"backtest_run_id": runID.String(),
		})

		finalRun, werr := w.waitBacktestTerminal(ctx, exp.UserID, runID)
		if werr != nil {
			candidates = append(candidates, failedCandidate(exp.ID, params, &runID, werr.Error()))
			w.emitProgressPayload(ctx, exp, progRun+0.02, "candidate_scored", werr.Error(), map[string]any{
				"candidate_index": i + 1,
				"candidate_total": total,
				"score":           0.0,
				"backtest_run_id": runID.String(),
			})
			continue
		}
		if finalRun == nil || !strings.EqualFold(strings.TrimSpace(finalRun.Status), "SUCCEEDED") {
			msg := "backtest failed"
			if finalRun != nil && finalRun.Error != "" {
				msg = finalRun.Error
			}
			candidates = append(candidates, failedCandidate(exp.ID, params, &runID, msg))
			w.emitProgressPayload(ctx, exp, progRun+0.02, "candidate_scored", msg, map[string]any{
				"candidate_index": i + 1,
				"candidate_total": total,
				"score":           0.0,
				"backtest_run_id": runID.String(),
			})
			continue
		}

		var metrics BacktestMetricsPython
		if len(finalRun.Metrics) > 0 {
			_ = json.Unmarshal(finalRun.Metrics, &metrics)
		}
		baseScore, components := ScoreFromBacktestMetrics(&metrics, exp.Objective)
		regimeLabel := ""
		if regimeOutcome != nil && !regimeOutcome.Skipped {
			regimeLabel = regimeOutcome.Regime
		}
		regimeFit := RegimeFitQDStyle(regimeLabel, components)
		finalScore := BlendExperimentOverall(baseScore, regimeFit)
		components["regime_fit"] = regimeFit
		components["primary_score"] = baseScore
		if regimeLabel != "" {
			components["detected_regime"] = regimeLabel
		}
		if regimeOutcome != nil && regimeOutcome.Skipped {
			components["regime_skipped"] = regimeOutcome.SkipReason
		}
		compJSON, _ := json.Marshal(components)
		paramJSON, _ := json.Marshal(params)
		grade := GradeFromScore(finalScore)
		summary := fmt.Sprintf("回测完成：综合 %.1f（%s），基准 %.1f，regime_fit %.1f，Sharpe %.2f，最大回撤 %.2f%%，交易 %d 笔",
			finalScore, grade, baseScore, regimeFit, metrics.SharpeRatio, metrics.MaxDrawdown*100, metrics.TotalTrades)
		rec := "复核参数与代码后，可再次回测或进入调度流程。"
		cid := uuid.New()
		// Sprint A: Build unified BacktestContextSnapshot from the successful backtest run.
		contextSnapJSON := buildCandidateContextSnapshotJSON(finalRun)
		candidates = append(candidates, repository.StrategyExperimentCandidate{
			ID:                  cid,
			ExperimentID:        exp.ID,
			Parameters:          paramJSON,
			BacktestRunID:       &runID,
			Score:               finalScore,
			Grade:               grade,
			ScoreComponents:     compJSON,
			Summary:             summary,
			Recommendation:      rec,
			ContextSnapshotJSON: contextSnapJSON,
		})
		w.emitProgressPayload(ctx, exp, progRun+0.02, "candidate_scored", summary, map[string]any{
			"candidate_index": i + 1,
			"candidate_total": total,
			"score":           finalScore,
			"backtest_run_id": runID.String(),
		})
	}

	if exp.JobID != nil {
		w.emitProgressPayload(ctx, exp, 0.92, "ranking", "ranking candidates by score", map[string]any{
			"candidate_total": total,
		})
	}

	// Sort by score desc and persist with ranks.
	for i := range candidates {
		candidates[i].Rank = 0
	}
	sort.SliceStable(candidates, func(i, j int) bool { return candidates[i].Score > candidates[j].Score })
	for i := range candidates {
		candidates[i].Rank = i + 1
		if err := w.expRepo.CreateCandidate(ctx, &candidates[i]); err != nil {
			logger.Warn("strategy-experiment-worker: insert candidate", zap.Error(err))
		}
	}
	var bestID *uuid.UUID
	if len(candidates) > 0 {
		id := candidates[0].ID
		bestID = &id
		_ = w.expRepo.SetBestCandidate(ctx, exp.ID, id)
	}
	fin := time.Now().UTC()
	_ = w.expRepo.FinalizeSuccess(ctx, exp.ID, bestID, fin)

	if exp.JobID != nil {
		_ = w.jobRepo.UpdateJobOutcome(ctx, *exp.JobID, "succeeded", "completed", 1, "strategy experiment completed", "", "")
		donePayload, _ := json.Marshal(map[string]any{
			"payload_schema_version": 1,
			"phase":                  "completed",
			"candidate_total":        total,
		})
		_ = w.jobRepo.AddEvent(ctx, &repository.JobEvent{
			JobID:    *exp.JobID,
			Type:     "completed",
			Status:   "succeeded",
			Progress: 1,
			Stage:    "completed",
			Message:  "strategy experiment completed",
			Payload:  donePayload,
		})
	}
	return nil
}

func (w *StrategyExperimentWorker) runRegimePhase(ctx context.Context, exp *repository.StrategyExperiment, symbol, tf string, from, to time.Time) *ExperimentRegimeOutcome {
	if w.regimeDet == nil {
		return &ExperimentRegimeOutcome{Skipped: true, SkipReason: "no_detector"}
	}
	if exp.JobID != nil {
		startPayload, _ := json.Marshal(map[string]any{
			"payload_schema_version": 1,
			"phase":                  "regime_detect",
			"state":                  "started",
		})
		_ = w.jobRepo.AddEvent(ctx, &repository.JobEvent{
			JobID:    *exp.JobID,
			Type:     "progress",
			Status:   "running",
			Progress: 0.08,
			Stage:    "regime_detect",
			Message:  "detecting market regime",
			Payload:  startPayload,
		})
	}
	out := w.regimeDet.Detect(ctx, exp.UserID, *exp.AccountID, symbol, tf, from, to)
	if b, err := out.MarshalSnapshotJSON(); err == nil && len(b) > 0 {
		_ = w.expRepo.UpdateDetectedRegimeSnapshot(ctx, exp.ID, string(b))
	}
	if exp.JobID != nil {
		st := "succeeded"
		if out.Skipped {
			st = "skipped"
		}
		donePayload, _ := json.Marshal(map[string]any{
			"payload_schema_version": 1,
			"phase":                  "regime_detect",
			"state":                  st,
			"regime":                 out.Regime,
			"skipped":                out.Skipped,
			"skip_reason":            out.SkipReason,
			"skipReason":             out.SkipReason,
		})
		_ = w.jobRepo.AddEvent(ctx, &repository.JobEvent{
			JobID:    *exp.JobID,
			Type:     "progress",
			Status:   "running",
			Progress: 0.1,
			Stage:    "regime_detect",
			Message:  "market regime phase complete",
			Payload:  donePayload,
		})
	}
	return out
}

func mustJSONParams(params map[string]any) []byte {
	b, _ := json.Marshal(params)
	return b
}

func failedCandidate(experimentID uuid.UUID, params map[string]any, runID *uuid.UUID, msg string) repository.StrategyExperimentCandidate {
	paramJSON, _ := json.Marshal(params)
	comp, _ := json.Marshal(map[string]any{"score_version": ExperimentScoreFormulaVersion, "error": msg})
	return repository.StrategyExperimentCandidate{
		ID:              uuid.New(),
		ExperimentID:    experimentID,
		Parameters:      paramJSON,
		BacktestRunID:   runID,
		Score:           0,
		Grade:           "D",
		ScoreComponents: comp,
		Summary:         "回测失败：" + msg,
		Recommendation:  "请检查账户行情、参数范围与策略代码后重试。",
	}
}

func (w *StrategyExperimentWorker) waitBacktestTerminal(ctx context.Context, userID, runID uuid.UUID) (*repository.BacktestRun, error) {
	deadline := time.Now().Add(25 * time.Minute)
	for time.Now().Before(deadline) {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		run, err := w.backtestSvc.Get(ctx, userID, runID)
		if err != nil {
			return nil, err
		}
		switch strings.ToUpper(strings.TrimSpace(run.Status)) {
		case "SUCCEEDED", "FAILED", "CANCELED", "CANCELLED":
			return run, nil
		}
		time.Sleep(w.pollInterval)
	}
	return nil, errors.New("backtest wait timeout")
}

func candidateProgressFraction(candidateIndexZeroBased, total int) float64 {
	if total <= 0 {
		return 0.12
	}
	// Map candidate loop into (0.12, 0.90] so ranking/completed stay above.
	p := 0.12 + 0.78*float64(candidateIndexZeroBased)/float64(total)
	if p > 0.9 {
		return 0.9
	}
	return p
}

func (w *StrategyExperimentWorker) emitProgress(ctx context.Context, exp *repository.StrategyExperiment, progress float64, stage, message string) {
	w.emitProgressPayload(ctx, exp, progress, stage, message, nil)
}

func (w *StrategyExperimentWorker) emitProgressPayload(ctx context.Context, exp *repository.StrategyExperiment, progress float64, stage, message string, extra map[string]any) {
	if exp.JobID == nil {
		return
	}
	payload := map[string]any{
		"payload_schema_version": 1,
		"phase":                  stage,
	}
	for k, v := range extra {
		payload[k] = v
	}
	b, _ := json.Marshal(payload)
	_ = w.jobRepo.UpdateJobProgress(ctx, *exp.JobID, "running", stage, progress, "")
	_ = w.jobRepo.AddEvent(ctx, &repository.JobEvent{
		JobID:    *exp.JobID,
		Type:     "progress",
		Status:   "running",
		Progress: progress,
		Stage:    stage,
		Message:  message,
		Payload:  b,
	})
}

func (w *StrategyExperimentWorker) failExperiment(ctx context.Context, exp *repository.StrategyExperiment, msg string) {
	fin := time.Now().UTC()
	_ = w.expRepo.FinalizeFailed(ctx, exp.ID, fin)
	if exp.JobID != nil {
		_ = w.jobRepo.UpdateJobOutcome(ctx, *exp.JobID, "failed", "failed", 1, "", "experiment_failed", truncateErr(msg, 2000))
		_ = w.jobRepo.AddEvent(ctx, &repository.JobEvent{
			JobID:    *exp.JobID,
			Type:     "failed",
			Status:   "failed",
			Progress: 1,
			Stage:    "failed",
			Message:  truncateErr(msg, 500),
		})
	}
}

func (w *StrategyExperimentWorker) cancelExperimentJob(ctx context.Context, exp *repository.StrategyExperiment, msg string) {
	if exp.JobID != nil {
		_, _ = w.jobRepo.CancelJob(ctx, exp.UserID, *exp.JobID)
		_ = w.jobRepo.AddEvent(ctx, &repository.JobEvent{
			JobID:    *exp.JobID,
			Type:     "cancelled",
			Status:   "cancelled",
			Progress: 1,
			Stage:    "cancelled",
			Message:  msg,
		})
	}
}

func truncateErr(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max]
}

// buildCandidateContextSnapshotJSON constructs a unified BacktestContextSnapshot JSON
// from a completed backtest run. (Sprint A: unified backtest context).
func buildCandidateContextSnapshotJSON(run *repository.BacktestRun) []byte {
	if run == nil {
		return nil
	}
	snap := map[string]interface{}{
		"account_id": run.AccountID.String(),
		"symbol":     run.Symbol,
		"timeframe":  run.Timeframe,
	}
	if run.InitialCapital != nil {
		snap["initial_capital"] = *run.InitialCapital
	}
	if run.FromTs != nil {
		snap["from"] = run.FromTs.UTC().Format(time.RFC3339)
	}
	if run.ToTs != nil {
		snap["to"] = run.ToTs.UTC().Format(time.RFC3339)
	}
	if len(run.CostModelSnapshot) > 0 {
		snap["cost_model_json"] = string(run.CostModelSnapshot)
	}
	if len(run.StrategyMetadataJSON) > 0 {
		snap["strategy_metadata_json"] = string(run.StrategyMetadataJSON)
	}
	if len(run.ParameterSnapshotJSON) > 0 {
		snap["parameter_snapshot_json"] = string(run.ParameterSnapshotJSON)
	}
	if len(run.RegimeAnalysis) > 0 {
		snap["regime_snapshot_json"] = string(run.RegimeAnalysis)
	}
	b, _ := json.Marshal(snap)
	return b
}
