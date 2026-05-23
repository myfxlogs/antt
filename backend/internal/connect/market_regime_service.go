package connect

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"connectrpc.com/connect"
	"github.com/google/uuid"
	"github.com/lib/pq"

	v1 "anttrader/gen/proto"
	"anttrader/internal/interceptor"
	"anttrader/internal/regime"
	"anttrader/internal/repository"
	"anttrader/internal/service"
)

type MarketRegimeService struct {
	repo      *repository.MarketRegimeRepository
	modelRepo *repository.MarketRegimeModelRepository
	auditRepo *repository.MarketRegimeModelAuditRepository
	klineSvc  *service.KlineService
	aiCfgSvc  *service.AIConfigService
}

func NewMarketRegimeService(repo *repository.MarketRegimeRepository, modelRepo *repository.MarketRegimeModelRepository, auditRepo *repository.MarketRegimeModelAuditRepository, klineSvc *service.KlineService, aiCfgSvc *service.AIConfigService) *MarketRegimeService {
	return &MarketRegimeService{repo: repo, modelRepo: modelRepo, auditRepo: auditRepo, klineSvc: klineSvc, aiCfgSvc: aiCfgSvc}
}

func (s *MarketRegimeService) DetectMarketRegime(ctx context.Context, req *connect.Request[v1.DetectMarketRegimeRequest]) (*connect.Response[v1.MarketRegime], error) {
	if s == nil || s.repo == nil || s.klineSvc == nil {
		return nil, connect.NewError(connect.CodeUnavailable, errors.New("market regime service not available"))
	}
	userID, err := getUserIDFromContext(ctx)
	if err != nil {
		return nil, err
	}
	accountID, err := parseRequestUUID(req.Msg.GetAccountId())
	if err != nil {
		return nil, err
	}
	// Sprint C: enforce agent token account/symbol allowlist.
	if err := interceptor.RequireAgentAccountAllowed(ctx, req.Msg.GetAccountId()); err != nil {
		return nil, err
	}
	if err := interceptor.RequireAgentSymbolAllowed(ctx, req.Msg.GetSymbol()); err != nil {
		return nil, err
	}
	count := int(req.Msg.GetCount())
	if count <= 0 {
		count = 120
	}
	if count > 500 {
		count = 500
	}
	from := ""
	to := ""
	var fromTime *time.Time
	var toTime *time.Time
	if req.Msg.GetFrom() != nil {
		v := req.Msg.GetFrom().AsTime()
		fromTime = &v
		from = v.Format(time.RFC3339)
	}
	if req.Msg.GetTo() != nil {
		v := req.Msg.GetTo().AsTime()
		toTime = &v
		to = v.Format(time.RFC3339)
	}
	klines, err := s.klineSvc.GetKlines(ctx, userID, accountID, &service.KlineRequest{AccountID: accountID.String(), Symbol: req.Msg.GetSymbol(), Timeframe: req.Msg.GetTimeframe(), From: from, To: to, Count: count})
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}
	if len(klines) < 2 {
		return nil, connect.NewError(connect.CodeFailedPrecondition, errors.New("not enough klines to detect market regime"))
	}

	// Regime detect requires an explicit user-owned model (no implicit "active model" fallback).
	var modelRow *repository.MarketRegimeModel
	var cfg repository.RegimeConfig
	if s.modelRepo == nil {
		cfg = repository.DefaultRegimeConfig()
	} else {
		if strings.TrimSpace(req.Msg.GetModelId()) == "" {
			return nil, connect.NewError(connect.CodeInvalidArgument, errors.New("model_id is required"))
		}
		modelID, err := parseRequestUUID(req.Msg.GetModelId())
		if err != nil {
			return nil, err
		}
		modelRow, err = s.modelRepo.Get(ctx, &userID, modelID)
		if err != nil {
			return nil, connect.NewError(connect.CodeNotFound, fmt.Errorf("model not found: %w", err))
		}
		cfg, _ = repository.ParseRegimeConfig(modelRow.ConfigJSON)
	}

	rLabel, confidence, features := regime.DetectRegimeFeatures(klinesToRegimeBars(klines), cfg)
	families := regime.StrategyFamilies(rLabel)
	featuresJSON, _ := json.Marshal(features)
	segment := map[string]any{"from": klines[0].OpenTime, "to": klines[len(klines)-1].CloseTime, "regime": rLabel, "confidence": confidence}
	segmentsJSON, _ := json.Marshal([]map[string]any{segment})

	inferenceSource := "backend_rule"
	modelVersion := "rule-v1"
	var modelID *uuid.UUID
	if modelRow != nil {
		modelVersion = modelRow.Version
		modelID = &modelRow.ID
		if modelRow.ModelType != "rule" {
			inferenceSource = "backend_rule"
		}
	}

	row := &repository.MarketRegime{
		UserID:           userID,
		AccountID:        accountID,
		Symbol:           req.Msg.GetSymbol(),
		Timeframe:        req.Msg.GetTimeframe(),
		Regime:           rLabel,
		Confidence:       confidence,
		Features:         featuresJSON,
		Segments:         segmentsJSON,
		StrategyFamilies: pq.StringArray(families),
		FromTime:         fromTime,
		ToTime:           toTime,
		ModelVersion:     modelVersion,
		ModelID:          modelID,
		InferenceSource:  inferenceSource,
	}
	if err := s.repo.Create(ctx, row); err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}
	return connect.NewResponse(marketRegimeToProto(row)), nil
}

func (s *MarketRegimeService) GetMarketRegime(ctx context.Context, req *connect.Request[v1.GetMarketRegimeRequest]) (*connect.Response[v1.MarketRegime], error) {
	if s == nil || s.repo == nil {
		return nil, connect.NewError(connect.CodeUnavailable, errors.New("market regime service not available"))
	}
	userID, err := getUserIDFromContext(ctx)
	if err != nil {
		return nil, err
	}
	id, err := parseRequestUUID(req.Msg.GetRegimeId())
	if err != nil {
		return nil, err
	}
	row, err := s.repo.Get(ctx, userID, id)
	if err != nil {
		if errors.Is(err, repository.ErrMarketRegimeNotFound) {
			return nil, connect.NewError(connect.CodeNotFound, err)
		}
		return nil, connect.NewError(connect.CodeInternal, err)
	}
	return connect.NewResponse(marketRegimeToProto(row)), nil
}

// ListMarketRegimeModels lists the caller's own models (no shared system rows in this list).
func (s *MarketRegimeService) ListMarketRegimeModels(ctx context.Context, req *connect.Request[v1.ListMarketRegimeModelsRequest]) (*connect.Response[v1.ListMarketRegimeModelsResponse], error) {
	if err := s.requireModelRepo(); err != nil {
		return nil, err
	}
	userID, err := getUserIDFromContext(ctx)
	if err != nil {
		return nil, err
	}
	limit := int(req.Msg.GetLimit())
	offset := int(req.Msg.GetOffset())
	rows, err := s.modelRepo.List(ctx, &userID, limit, offset)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}
	out := make([]*v1.MarketRegimeModel, 0, len(rows))
	for i := range rows {
		out = append(out, marketRegimeModelToProto(&rows[i]))
	}
	return connect.NewResponse(&v1.ListMarketRegimeModelsResponse{Models: out}), nil
}

// GetMarketRegimeModel returns a single model by ID
func (s *MarketRegimeService) GetMarketRegimeModel(ctx context.Context, req *connect.Request[v1.GetMarketRegimeModelRequest]) (*connect.Response[v1.MarketRegimeModel], error) {
	if err := s.requireModelRepo(); err != nil {
		return nil, err
	}
	userID, err := getUserIDFromContext(ctx)
	if err != nil {
		return nil, err
	}
	modelID, err := parseRequestUUID(req.Msg.GetModelId())
	if err != nil {
		return nil, err
	}
	row, err := s.modelRepo.Get(ctx, &userID, modelID)
	if err != nil {
		if errors.Is(err, repository.ErrMarketRegimeModelNotFound) {
			return nil, connect.NewError(connect.CodeNotFound, err)
		}
		return nil, connect.NewError(connect.CodeInternal, err)
	}
	return connect.NewResponse(marketRegimeModelToProto(row)), nil
}

// CreateMarketRegimeModel creates a new draft model
func (s *MarketRegimeService) CreateMarketRegimeModel(ctx context.Context, req *connect.Request[v1.CreateMarketRegimeModelRequest]) (*connect.Response[v1.MarketRegimeModel], error) {
	if err := s.requireModelRepo(); err != nil {
		return nil, err
	}
	userID, err := getUserIDFromContext(ctx)
	if err != nil {
		return nil, err
	}
	name := strings.TrimSpace(req.Msg.GetName())
	if name == "" {
		return nil, connect.NewError(connect.CodeInvalidArgument, errors.New("name is required"))
	}
	modelType := req.Msg.GetModelType()
	if modelType == "" {
		modelType = "rule"
	}
	desc := req.Msg.GetDescription()
	cfg := req.Msg.GetConfigJson()
	var cfgMap map[string]interface{}
	if cfg == nil {
		cfgMap = map[string]interface{}{}
	} else {
		cfgMap = cfg.AsMap()
	}
	configBytes, err := json.Marshal(cfgMap)
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, fmt.Errorf("invalid config: %w", err))
	}
	version := fmt.Sprintf("rule-%s", time.Now().Format("20060102-150405"))
	row := &repository.MarketRegimeModel{
		UserID:      &userID,
		Name:        name,
		Version:     version,
		ModelType:   modelType,
		Status:      "draft",
		ConfigJSON:  configBytes,
		Description: desc,
		CreatedBy:   &userID,
	}
	if err := s.modelRepo.Create(ctx, row); err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}
	s.writeAudit(ctx, &userID, row.ID, "create", nil, row)
	return connect.NewResponse(marketRegimeModelToProto(row)), nil
}

// UpdateMarketRegimeModelConfig updates parameters of a draft model
func (s *MarketRegimeService) UpdateMarketRegimeModelConfig(ctx context.Context, req *connect.Request[v1.UpdateMarketRegimeModelConfigRequest]) (*connect.Response[v1.MarketRegimeModel], error) {
	if err := s.requireModelRepo(); err != nil {
		return nil, err
	}
	userID, err := getUserIDFromContext(ctx)
	if err != nil {
		return nil, err
	}
	modelID, err := parseRequestUUID(req.Msg.GetModelId())
	if err != nil {
		return nil, err
	}
	configBytes, err := json.Marshal(req.Msg.GetConfigJson().AsMap())
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, fmt.Errorf("invalid config: %w", err))
	}
	row, err := s.modelRepo.UpdateConfig(ctx, modelID, &userID, configBytes, "")
	if err != nil {
		if errors.Is(err, repository.ErrMarketRegimeModelNotFound) {
			return nil, connect.NewError(connect.CodeNotFound, err)
		}
		if errors.Is(err, repository.ErrNotDraft) {
			return nil, connect.NewError(connect.CodeFailedPrecondition, err)
		}
		return nil, connect.NewError(connect.CodeInternal, err)
	}
	s.writeAudit(ctx, &userID, modelID, "update_config", nil, row)
	return connect.NewResponse(marketRegimeModelToProto(row)), nil
}

// ActivateMarketRegimeModel sets a model as active
func (s *MarketRegimeService) ActivateMarketRegimeModel(ctx context.Context, req *connect.Request[v1.ActivateMarketRegimeModelRequest]) (*connect.Response[v1.MarketRegimeModel], error) {
	if err := s.requireModelRepo(); err != nil {
		return nil, err
	}
	userID, err := getUserIDFromContext(ctx)
	if err != nil {
		return nil, err
	}
	modelID, err := parseRequestUUID(req.Msg.GetModelId())
	if err != nil {
		return nil, err
	}
	row, err := s.modelRepo.Activate(ctx, modelID, &userID)
	if err != nil {
		if errors.Is(err, repository.ErrMarketRegimeModelNotFound) {
			return nil, connect.NewError(connect.CodeNotFound, err)
		}
		return nil, connect.NewError(connect.CodeInternal, err)
	}
	s.writeAudit(ctx, &userID, modelID, "activate", nil, row)
	return connect.NewResponse(marketRegimeModelToProto(row)), nil
}

// ArchiveMarketRegimeModel archives a non-active model
func (s *MarketRegimeService) ArchiveMarketRegimeModel(ctx context.Context, req *connect.Request[v1.ArchiveMarketRegimeModelRequest]) (*connect.Response[v1.MarketRegimeModel], error) {
	if err := s.requireModelRepo(); err != nil {
		return nil, err
	}
	userID, err := getUserIDFromContext(ctx)
	if err != nil {
		return nil, err
	}
	modelID, err := parseRequestUUID(req.Msg.GetModelId())
	if err != nil {
		return nil, err
	}
	row, err := s.modelRepo.Archive(ctx, modelID, &userID)
	if err != nil {
		if errors.Is(err, repository.ErrMarketRegimeModelNotFound) {
			return nil, connect.NewError(connect.CodeNotFound, err)
		}
		return nil, connect.NewError(connect.CodeFailedPrecondition, err)
	}
	s.writeAudit(ctx, &userID, modelID, "archive", nil, row)
	return connect.NewResponse(marketRegimeModelToProto(row)), nil
}

// RollbackMarketRegimeModel restores the previous active version
func (s *MarketRegimeService) RollbackMarketRegimeModel(ctx context.Context, req *connect.Request[v1.RollbackMarketRegimeModelRequest]) (*connect.Response[v1.MarketRegimeModel], error) {
	if err := s.requireModelRepo(); err != nil {
		return nil, err
	}
	userID, err := getUserIDFromContext(ctx)
	if err != nil {
		return nil, err
	}
	modelID, err := parseRequestUUID(req.Msg.GetModelId())
	if err != nil {
		return nil, err
	}
	row, err := s.modelRepo.Rollback(ctx, modelID, &userID)
	if err != nil {
		if errors.Is(err, repository.ErrMarketRegimeModelNotFound) || errors.Is(err, repository.ErrNoPreviousActive) {
			return nil, connect.NewError(connect.CodeNotFound, err)
		}
		return nil, connect.NewError(connect.CodeInternal, err)
	}
	s.writeAudit(ctx, &userID, modelID, "rollback", nil, row)
	return connect.NewResponse(marketRegimeModelToProto(row)), nil
}
