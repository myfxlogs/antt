package connect

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"connectrpc.com/connect"
	"github.com/google/uuid"
	"google.golang.org/protobuf/types/known/timestamppb"

	v1 "anttrader/gen/proto"
	"anttrader/internal/interceptor"
	"anttrader/internal/repository"
	"anttrader/internal/service"
)

type StrategyIdeService struct {
	accountRepo *repository.AccountRepository
	pythonSvc   *service.PythonStrategyService
	klineSvc    *service.KlineService
	templateSvc *service.StrategyTemplateService
}

func NewStrategyIdeService(accountRepo *repository.AccountRepository, pythonSvc *service.PythonStrategyService, klineSvc *service.KlineService, templateSvc *service.StrategyTemplateService) *StrategyIdeService {
	return &StrategyIdeService{accountRepo: accountRepo, pythonSvc: pythonSvc, klineSvc: klineSvc, templateSvc: templateSvc}
}

func (s *StrategyIdeService) GetIdeContext(ctx context.Context, req *connect.Request[v1.GetIdeContextRequest]) (*connect.Response[v1.GetIdeContextResponse], error) {
	userID, err := getUserIDFromContext(ctx)
	if err != nil {
		return nil, err
	}
	out := &v1.GetIdeContextResponse{
		Timeframes:            []string{"M1", "M5", "M15", "M30", "H1", "H4", "D1"},
		DefaultInitialCapital: 10000,
		SuggestedSymbols:      []string{"EURUSD", "GBPUSD", "XAUUSD", "USDJPY"},
	}
	tid := strings.TrimSpace(req.Msg.GetTemplateId())
	if tid != "" && s.templateSvc != nil {
		id, perr := uuid.Parse(tid)
		if perr != nil {
			return nil, connect.NewError(connect.CodeInvalidArgument, perr)
		}
		tpl, err := s.templateSvc.GetTemplate(ctx, id)
		if err != nil {
			return nil, connect.NewError(connect.CodeNotFound, err)
		}
		if tpl.UserID != userID && !tpl.IsPublic && !tpl.IsSystem {
			return nil, connect.NewError(connect.CodePermissionDenied, errors.New("forbidden"))
		}
		out.Template = &v1.StrategyIdeTemplateSummary{
			Id:           tpl.ID.String(),
			Name:         tpl.Name,
			Description:  tpl.Description,
			Code:         tpl.Code,
			StrategyType: tpl.StrategyType,
		}
	}
	aid := strings.TrimSpace(req.Msg.GetAccountId())
	if aid != "" && s.accountRepo != nil {
		accID, perr := uuid.Parse(aid)
		if perr != nil {
			return nil, connect.NewError(connect.CodeInvalidArgument, perr)
		}
		if acc, err := s.accountRepo.GetByID(ctx, accID); err != nil || acc == nil || acc.UserID != userID {
			return nil, connect.NewError(connect.CodePermissionDenied, errors.New("invalid account"))
		}
	}
	return connect.NewResponse(out), nil
}

func (s *StrategyIdeService) ValidateDraft(ctx context.Context, req *connect.Request[v1.ValidateDraftRequest]) (*connect.Response[v1.ValidateDraftResponse], error) {
	if err := interceptor.RequireScopes(ctx, interceptor.ScopeStrategyRun); err != nil {
		return nil, err
	}
	if s.pythonSvc == nil {
		return nil, connect.NewError(connect.CodeUnavailable, errors.New("strategy engine unavailable"))
	}
	code := req.Msg.GetCode()
	val, err := s.pythonSvc.ValidateStrategy(ctx, code)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}
	metaPB, mErr := metadataFromPython(ctx, s.pythonSvc, code)
	if mErr != nil {
		metaPB = &v1.StrategyMetadata{Warnings: []string{"metadata: " + mErr.Error()}}
	}
	warn := append([]string{}, val.Warnings...)
	warn = append(warn, metaPB.GetWarnings()...)
	return connect.NewResponse(&v1.ValidateDraftResponse{
		Valid:    val.Valid,
		Errors:   val.Errors,
		Warnings: warn,
		Metadata: metaPB,
	}), nil
}

func (s *StrategyIdeService) ExtractMetadata(ctx context.Context, req *connect.Request[v1.ExtractMetadataRequest]) (*connect.Response[v1.ExtractMetadataResponse], error) {
	if err := interceptor.RequireScopes(ctx, interceptor.ScopeStrategyRun); err != nil {
		return nil, err
	}
	if s.pythonSvc == nil {
		return nil, connect.NewError(connect.CodeUnavailable, errors.New("strategy engine unavailable"))
	}
	metaPB, err := metadataFromPython(ctx, s.pythonSvc, req.Msg.GetCode())
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}
	return connect.NewResponse(&v1.ExtractMetadataResponse{Metadata: metaPB}), nil
}

func (s *StrategyIdeService) PreviewSignals(ctx context.Context, req *connect.Request[v1.PreviewSignalsRequest]) (*connect.Response[v1.PreviewSignalsResponse], error) {
	if err := interceptor.RequireScopes(ctx, interceptor.ScopeStrategyRun); err != nil {
		return nil, err
	}
	if s.pythonSvc == nil || s.klineSvc == nil {
		return nil, connect.NewError(connect.CodeUnavailable, errors.New("strategy preview unavailable"))
	}
	userID, err := getUserIDFromContext(ctx)
	if err != nil {
		return nil, err
	}
	accountID, err := uuid.Parse(strings.TrimSpace(req.Msg.GetAccountId()))
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	}
	// Sprint C: enforce agent token account/symbol allowlist.
	if err := interceptor.RequireAgentAccountAllowed(ctx, req.Msg.GetAccountId()); err != nil {
		return nil, err
	}
	if err := interceptor.RequireAgentSymbolAllowed(ctx, req.Msg.GetSymbol()); err != nil {
		return nil, err
	}
	acc, err := s.accountRepo.GetByID(ctx, accountID)
	if err != nil || acc == nil || acc.UserID != userID {
		return nil, connect.NewError(connect.CodePermissionDenied, errors.New("invalid account"))
	}
	previewBars := 500
	tf := req.Msg.GetTimeframe()
	tfMin := timeframeToMinutes(tf)
	from := time.Now().Add(-time.Duration(previewBars*tfMin*2) * time.Minute).Format("2006-01-02T15:04:05")
	klines, err := s.klineSvc.GetKlines(ctx, userID, accountID, &service.KlineRequest{
		AccountID: accountID.String(),
		Symbol:    req.Msg.GetSymbol(),
		Timeframe: tf,
		From:      from,
		Count:     previewBars,
	})
	if err != nil {
		return connect.NewResponse(&v1.PreviewSignalsResponse{Success: false, Error: err.Error()}), nil
	}
	execCtx := map[string]interface{}{
		"account_id": accountID.String(),
		"account":    map[string]interface{}{"id": accountID.String()},
		"symbol":     req.Msg.GetSymbol(),
		"timeframe":  tf,
	}
	resp, err := s.pythonSvc.ExecuteStrategy(ctx, uuid.New(), req.Msg.GetCode(), klines, req.Msg.GetSymbol(), tf, execCtx)
	if err != nil {
		return connect.NewResponse(&v1.PreviewSignalsResponse{Success: false, Error: err.Error()}), nil
	}
	out := &v1.PreviewSignalsResponse{Success: resp.Success, Logs: resp.Logs, Error: resp.Error}
	if resp.Signal != nil {
		out.Signal = &v1.StrategySignal{
			Id:         uuid.New().String(),
			StrategyId: resp.Signal.Symbol,
			AccountId:  accountID.String(),
			Symbol:     resp.Signal.Symbol,
			SignalType: resp.Signal.Signal,
			Volume:     resp.Signal.Volume,
			Price:      resp.Signal.Price,
			StopLoss:   resp.Signal.StopLoss,
			TakeProfit: resp.Signal.TakeProfit,
			Reason:     resp.Signal.Reason,
			CreatedAt:  timestamppb.Now(),
		}
	}
	return connect.NewResponse(out), nil
}

func metadataFromPython(ctx context.Context, py *service.PythonStrategyService, code string) (*v1.StrategyMetadata, error) {
	_ = ctx
	if py == nil {
		return &v1.StrategyMetadata{}, nil
	}
	m, err := py.ExtractStrategyMetadata(ctx, code)
	if err != nil || m == nil {
		return nil, err
	}
	out := &v1.StrategyMetadata{
		StrategyType:        m.StrategyType,
		Name:                m.Name,
		Description:         m.Description,
		RequiredColumns:     append([]string(nil), m.RequiredColumns...),
		SupportedTimeframes: append([]string(nil), m.SupportedTimeframes...),
		Warnings:            append([]string(nil), m.Warnings...),
		RiskDefaults:        map[string]string{},
	}
	if m.RiskDefaults != nil {
		for k, v := range m.RiskDefaults {
			out.RiskDefaults[k] = v
		}
	}
	for _, p := range m.Parameters {
		key := p["key"]
		typ := p["type"]
		desc := p["description"]
		out.Parameters = append(out.Parameters, &v1.StrategyMetadataParameter{
			Key:          key,
			ValueType:    typ,
			DefaultValue: metadataDefaultString(p["default"]),
			Description:  desc,
		})
	}
	return out, nil
}

func metadataDefaultString(v interface{}) string {
	if v == nil {
		return ""
	}
	switch t := v.(type) {
	case string:
		return t
	case float64:
		return strconv.FormatFloat(t, 'f', -1, 64)
	case bool:
		return strconv.FormatBool(t)
	case int:
		return strconv.Itoa(t)
	case int64:
		return strconv.FormatInt(t, 10)
	default:
		return strings.TrimSpace(fmt.Sprint(t))
	}
}
