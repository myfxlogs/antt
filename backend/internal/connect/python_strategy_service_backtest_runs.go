package connect

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"connectrpc.com/connect"
	"github.com/google/uuid"

	v1 "anttrader/gen/proto"
	"anttrader/internal/interceptor"
	"anttrader/internal/service"
)

func (s *PythonStrategyService) StartBacktestRun(ctx context.Context, req *connect.Request[v1.StartBacktestRunRequest]) (*connect.Response[v1.StartBacktestRunResponse], error) {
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

	accountID, err := uuid.Parse(req.Msg.AccountId)
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	}
	// Sprint C: enforce agent token account/symbol allowlist.
	if err := interceptor.RequireAgentAccountAllowed(ctx, req.Msg.AccountId); err != nil {
		return nil, err
	}
	if err := interceptor.RequireAgentSymbolAllowed(ctx, req.Msg.Symbol); err != nil {
		return nil, err
	}

	// Hard limits to prevent users from overwhelming the server.
	maxActivePerUser := s.getIntConfig(ctx, "backtest.max_active_per_user", 2)
	maxActivePerAccount := s.getIntConfig(ctx, "backtest.max_active_per_account", 1)
	maxPendingPerUser := s.getIntConfig(ctx, "backtest.max_pending_per_user", 10)
	maxStartPerMinute := s.getIntConfig(ctx, "backtest.max_start_per_minute", 6)

	if n, cerr := s.backtestRun.CountActiveByUser(ctx, userID); cerr == nil && n >= maxActivePerUser {
		return nil, connect.NewError(connect.CodeResourceExhausted, fmt.Errorf("too many active backtests (limit %d)", maxActivePerUser))
	}
	if n, cerr := s.backtestRun.CountActiveByAccount(ctx, userID, accountID); cerr == nil && n >= maxActivePerAccount {
		return nil, connect.NewError(connect.CodeResourceExhausted, fmt.Errorf("too many active backtests for this account (limit %d)", maxActivePerAccount))
	}
	if n, cerr := s.backtestRun.CountPendingByUser(ctx, userID); cerr == nil && n >= maxPendingPerUser {
		return nil, connect.NewError(connect.CodeResourceExhausted, fmt.Errorf("too many pending backtests (limit %d)", maxPendingPerUser))
	}
	if n, cerr := s.backtestRun.CountRecentStartsByUser(ctx, userID, time.Now().Add(-1*time.Minute)); cerr == nil && n >= maxStartPerMinute {
		return nil, connect.NewError(connect.CodeResourceExhausted, fmt.Errorf("too many backtest starts per minute (limit %d)", maxStartPerMinute))
	}

	modeStr, fromT, toT, dsid, err := validateStartBacktestRunRequest(req.Msg)
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	}

	var templateID *uuid.UUID
	if req.Msg.GetTemplateId() != "" {
		id, perr := uuid.Parse(req.Msg.GetTemplateId())
		if perr != nil {
			return nil, connect.NewError(connect.CodeInvalidArgument, errors.New("invalid template_id"))
		}
		templateID = &id
	}
	var templateDraftID *uuid.UUID
	if req.Msg.GetTemplateDraftId() != "" {
		id, perr := uuid.Parse(req.Msg.GetTemplateDraftId())
		if perr != nil {
			return nil, connect.NewError(connect.CodeInvalidArgument, errors.New("invalid template_draft_id"))
		}
		templateDraftID = &id
	}

	// Phase B2: normalise extra_symbols (dedupe + strip primary/blank entries)
	// before we persist them.
	extraSymbols := normalizeExtraSymbols(req.Msg.GetExtraSymbols(), req.Msg.Symbol)

	runID, err := s.backtestRun.CreatePending(ctx, &service.CreateBacktestRunRequest{
		UserID:          userID,
		AccountID:       accountID,
		Symbol:          req.Msg.Symbol,
		Timeframe:       req.Msg.Timeframe,
		DatasetID:       dsid,
		Mode:            modeStr,
		FromTs:          fromT,
		ToTs:            toT,
		StrategyCode:    req.Msg.Code,
		InitialCapital:  req.Msg.InitialCapital,
		TemplateID:      templateID,
		TemplateDraftID: templateDraftID,
		ExtraSymbols:    extraSymbols,
		OOSSplitRatio:   req.Msg.GetOosSplitRatio(),
	})
	if err != nil {
		return nil, err
	}

	return connect.NewResponse(&v1.StartBacktestRunResponse{RunId: runID.String()}), nil
}

func (s *PythonStrategyService) CancelBacktestRun(ctx context.Context, req *connect.Request[v1.CancelBacktestRunRequest]) (*connect.Response[v1.CancelBacktestRunResponse], error) {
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
	if err := s.backtestRun.RequestCancel(ctx, userID, id); err != nil {
		return nil, err
	}
	run, err := s.backtestRun.Get(ctx, userID, id)
	if err != nil {
		return nil, err
	}
	return connect.NewResponse(&v1.CancelBacktestRunResponse{Run: toProtoBacktestRun(run)}), nil
}

func (s *PythonStrategyService) DeleteBacktestRun(ctx context.Context, req *connect.Request[v1.DeleteBacktestRunRequest]) (*connect.Response[v1.DeleteBacktestRunResponse], error) {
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
	deleted, err := s.backtestRun.Delete(ctx, userID, id)
	if err != nil {
		return nil, err
	}
	return connect.NewResponse(&v1.DeleteBacktestRunResponse{Deleted: deleted}), nil
}

// normalizeExtraSymbols trims whitespace, drops empties, drops the primary
// symbol, and de-duplicates while preserving caller order. Returns nil when
// no secondary symbols remain (callers treat nil/empty identically).
func normalizeExtraSymbols(raw []string, primary string) []string {
	if len(raw) == 0 {
		return nil
	}
	seen := make(map[string]struct{}, len(raw))
	out := make([]string, 0, len(raw))
	for _, s := range raw {
		s = strings.TrimSpace(s)
		if s == "" || s == primary {
			continue
		}
		if _, dup := seen[s]; dup {
			continue
		}
		seen[s] = struct{}{}
		out = append(out, s)
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

func validateStartBacktestRunRequest(req *v1.StartBacktestRunRequest) (mode string, fromT, toT *time.Time, dsid *uuid.UUID, err error) {
	if req == nil {
		return "", nil, nil, nil, errors.New("nil request")
	}
	if req.Code == "" {
		return "", nil, nil, nil, errors.New("code is required")
	}
	if req.AccountId == "" {
		return "", nil, nil, nil, errors.New("account_id is required")
	}
	if req.Symbol == "" {
		return "", nil, nil, nil, errors.New("symbol is required")
	}
	if req.Timeframe == "" {
		return "", nil, nil, nil, errors.New("timeframe is required")
	}
	if req.InitialCapital <= 0 {
		return "", nil, nil, nil, errors.New("initial_capital must be > 0")
	}

	switch req.Mode {
	case v1.BacktestRunMode_BACKTEST_RUN_MODE_KLINE_RANGE:
		if req.From == nil || req.To == nil {
			return "", nil, nil, nil, errors.New("from/to are required for KLINE_RANGE")
		}
		f := req.From.AsTime().UTC()
		t := req.To.AsTime().UTC()
		if !f.Before(t) {
			return "", nil, nil, nil, errors.New("from must be < to")
		}
		if req.GetDatasetId() != "" {
			return "", nil, nil, nil, errors.New("dataset_id must be empty for KLINE_RANGE")
		}
		return "KLINE_RANGE", &f, &t, nil, nil

	case v1.BacktestRunMode_BACKTEST_RUN_MODE_DATASET:
		if req.GetDatasetId() == "" {
			return "", nil, nil, nil, errors.New("dataset_id is required for DATASET")
		}
		if req.From != nil || req.To != nil {
			return "", nil, nil, nil, errors.New("from/to must be empty for DATASET")
		}
		id, perr := uuid.Parse(req.GetDatasetId())
		if perr != nil {
			return "", nil, nil, nil, errors.New("invalid dataset_id")
		}
		return "DATASET", nil, nil, &id, nil

	default:
		return "", nil, nil, nil, errors.New("mode is required")
	}
}
