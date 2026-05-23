package connect

import (
	"encoding/json"
	"strings"

	"google.golang.org/protobuf/types/known/structpb"
	"google.golang.org/protobuf/types/known/timestamppb"

	v1 "anttrader/gen/proto"
	"anttrader/internal/repository"
)

func toProtoBacktestRun(run *repository.BacktestRun) *v1.BacktestRun {
	if run == nil {
		return nil
	}
	out := &v1.BacktestRun{
		Id:        run.ID.String(),
		AccountId: run.AccountID.String(),
		Symbol:    run.Symbol,
		Timeframe: run.Timeframe,
		Error:     run.Error,
		CreatedAt: timestamppb.New(run.CreatedAt.UTC()),
	}
	if run.DatasetID != nil {
		d := run.DatasetID.String()
		out.DatasetId = &d
	}
	if run.PythonServiceVersion != nil {
		out.PythonServiceVersion = run.PythonServiceVersion
	}
	if run.StartedAt != nil {
		out.StartedAt = timestamppb.New(run.StartedAt.UTC())
	}
	if run.FinishedAt != nil {
		out.FinishedAt = timestamppb.New(run.FinishedAt.UTC())
	}
	if run.FromTs != nil {
		out.From = timestamppb.New(run.FromTs.UTC())
	}
	if run.ToTs != nil {
		out.To = timestamppb.New(run.ToTs.UTC())
	}
	if run.TemplateID != nil {
		id := run.TemplateID.String()
		out.TemplateId = &id
	}
	if run.TemplateDraftID != nil {
		id := run.TemplateDraftID.String()
		out.TemplateDraftId = &id
	}
	if len(run.ExtraSymbols) > 0 {
		out.ExtraSymbols = []string(run.ExtraSymbols)
	}

	switch run.Mode {
	case "DATASET":
		out.Mode = v1.BacktestRunMode_BACKTEST_RUN_MODE_DATASET
	case "KLINE_RANGE":
		out.Mode = v1.BacktestRunMode_BACKTEST_RUN_MODE_KLINE_RANGE
	default:
		out.Mode = v1.BacktestRunMode_BACKTEST_RUN_MODE_UNSPECIFIED
	}

	switch run.Status {
	case "PENDING":
		out.Status = v1.BacktestRunStatus_BACKTEST_RUN_STATUS_PENDING
	case "RUNNING":
		out.Status = v1.BacktestRunStatus_BACKTEST_RUN_STATUS_RUNNING
	case "SUCCEEDED":
		out.Status = v1.BacktestRunStatus_BACKTEST_RUN_STATUS_SUCCEEDED
	case "FAILED":
		out.Status = v1.BacktestRunStatus_BACKTEST_RUN_STATUS_FAILED
	case "CANCEL_REQUESTED":
		out.Status = v1.BacktestRunStatus_BACKTEST_RUN_STATUS_CANCEL_REQUESTED
	case "CANCELED":
		out.Status = v1.BacktestRunStatus_BACKTEST_RUN_STATUS_CANCELED
	default:
		out.Status = v1.BacktestRunStatus_BACKTEST_RUN_STATUS_UNSPECIFIED
	}
	out.IsTerminal = run.Status == "SUCCEEDED" || run.Status == "FAILED" || run.Status == "CANCELED"
	out.IsSucceeded = run.Status == "SUCCEEDED"

	if len(run.RegimeAnalysis) > 0 {
		ra := &structpb.Struct{}
		_ = json.Unmarshal(run.RegimeAnalysis, ra)
		out.RegimeAnalysis = ra
	}

	if run.EngineVersion != nil && *run.EngineVersion != "" {
		out.EngineVersion = run.EngineVersion
	}
	if len(run.StrategyMetadataJSON) > 0 {
		s := string(run.StrategyMetadataJSON)
		out.StrategyMetadataJson = &s
	}
	if len(run.ParameterSnapshotJSON) > 0 {
		s := string(run.ParameterSnapshotJSON)
		out.ParameterSnapshotJson = &s
	}
	if len(run.MarketWindowSnapshotJSON) > 0 {
		s := string(run.MarketWindowSnapshotJSON)
		out.MarketWindowSnapshotJson = &s
	}
	if len(run.RiskAssessmentJSON) > 0 {
		s := string(run.RiskAssessmentJSON)
		out.RiskAssessmentJson = &s
	}
	if run.ReproducibilityKey != nil && *run.ReproducibilityKey != "" {
		out.ReproducibilityKey = run.ReproducibilityKey
	}
	out.FailureCategory = mapFailureCategory(run.FailureCategory, run.Status)
	if len(run.CostModelSnapshot) > 0 {
		s := string(run.CostModelSnapshot)
		out.CostModelSnapshotJson = &s
	}

	// Sprint A: InitialCapital
	if run.InitialCapital != nil {
		out.InitialCapital = run.InitialCapital
	}

	// Sprint A: Build unified BacktestContextSnapshot from existing fields
	out.ContextSnapshot = buildContextSnapshot(run)

	return out
}

// buildContextSnapshot assembles a BacktestContextSnapshot from repository fields.
func buildContextSnapshot(run *repository.BacktestRun) *v1.BacktestContextSnapshot {
	snap := &v1.BacktestContextSnapshot{
		AccountId: run.AccountID.String(),
		Symbol:    run.Symbol,
		Timeframe: run.Timeframe,
	}
	if run.InitialCapital != nil {
		snap.InitialCapital = *run.InitialCapital
	}
	if run.FromTs != nil {
		snap.From = timestamppb.New(run.FromTs.UTC())
	}
	if run.ToTs != nil {
		snap.To = timestamppb.New(run.ToTs.UTC())
	}
	if len(run.CostModelSnapshot) > 0 {
		cs := string(run.CostModelSnapshot)
		snap.CostModelJson = &cs
		// Extract leverage & contract_size from cost model snapshot if available
		var cm map[string]interface{}
		if err := json.Unmarshal(run.CostModelSnapshot, &cm); err == nil {
			if l, ok := cm["leverage"].(float64); ok {
				snap.Leverage = &l
			}
			if cs, ok := cm["contract_size"].(float64); ok {
				snap.ContractSize = &cs
			}
		}
	}
	if len(run.StrategyMetadataJSON) > 0 {
		s := string(run.StrategyMetadataJSON)
		snap.StrategyMetadataJson = &s
	}
	if len(run.ParameterSnapshotJSON) > 0 {
		s := string(run.ParameterSnapshotJSON)
		snap.ParameterSnapshotJson = &s
	}
	if len(run.RegimeAnalysis) > 0 {
		s := string(run.RegimeAnalysis)
		snap.RegimeSnapshotJson = &s
	}
	return snap
}

func mapFailureCategory(cat *string, status string) v1.BacktestFailureCategory {
	if cat != nil {
		switch strings.ToUpper(strings.TrimSpace(*cat)) {
		case "NONE":
			return v1.BacktestFailureCategory_BACKTEST_FAILURE_CATEGORY_NONE
		case "CODE_ERROR":
			return v1.BacktestFailureCategory_BACKTEST_FAILURE_CATEGORY_CODE_ERROR
		case "DATA_ERROR":
			return v1.BacktestFailureCategory_BACKTEST_FAILURE_CATEGORY_DATA_ERROR
		case "ACCOUNT_SYMBOL_ERROR":
			return v1.BacktestFailureCategory_BACKTEST_FAILURE_CATEGORY_ACCOUNT_SYMBOL_ERROR
		case "ENGINE_ERROR":
			return v1.BacktestFailureCategory_BACKTEST_FAILURE_CATEGORY_ENGINE_ERROR
		case "UNKNOWN":
			return v1.BacktestFailureCategory_BACKTEST_FAILURE_CATEGORY_UNKNOWN
		}
	}
	if status == "FAILED" {
		return v1.BacktestFailureCategory_BACKTEST_FAILURE_CATEGORY_UNKNOWN
	}
	if status == "SUCCEEDED" {
		return v1.BacktestFailureCategory_BACKTEST_FAILURE_CATEGORY_NONE
	}
	return v1.BacktestFailureCategory_BACKTEST_FAILURE_CATEGORY_UNSPECIFIED
}
