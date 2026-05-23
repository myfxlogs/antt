package research

import (
	"context"

	"github.com/google/uuid"

	proto "anttrader/gen/proto"
)

// ── Inline interfaces to avoid circular imports ──

type factorListProvider interface {
	ListFactors(ctx context.Context, kind proto.FactorKind, status proto.FactorStatus, source, category string, limit, offset int) ([]*proto.ResearchFactor, error)
}

type signalListProvider interface {
	ListSignals(ctx context.Context, status proto.SignalStatus, limit, offset int) ([]*proto.ResearchSignal, error)
}

type modelListProvider interface {
	ListModels(ctx context.Context, status proto.ModelStatus, limit, offset int) ([]*proto.ResearchModel, error)
}

// ── Interface ──

// ContextAssembler injects approved research products into strategy generation context.
type ContextAssembler interface {
	Assemble(ctx context.Context, userID uuid.UUID, req *proto.AssembleContextRequest) (*proto.StrategyAIContext, error)
}

// ── Implementation ──

type contextAssembler struct {
	factors factorListProvider
	signals signalListProvider
	models  modelListProvider
}

// NewContextAssembler constructs a ContextAssembler.
func NewContextAssembler(
	factors factorListProvider,
	signals signalListProvider,
	models modelListProvider,
) ContextAssembler {
	return &contextAssembler{
		factors: factors,
		signals: signals,
		models:  models,
	}
}

// ── Assemble ──

func (a *contextAssembler) Assemble(ctx context.Context, userID uuid.UUID, req *proto.AssembleContextRequest) (*proto.StrategyAIContext, error) {
	ctxObj := &proto.StrategyAIContext{
		Instrument:          req.GetSymbol(),
		Regime:              "", // stub
		IndicatorsWhitelist: defaultIndicatorsWhitelist(),
		EvaluationMetrics:   defaultEvaluationMetrics(),
	}

	// 1. Approved factors
	factors, err := a.factors.ListFactors(ctx, proto.FactorKind_FACTOR_KIND_UNSPECIFIED, proto.FactorStatus_FACTOR_STATUS_APPROVED, "", "", 200, 0)
	if err != nil {
		factors = nil
	}
	ctxObj.AvailableFactors = factorsToCards(factors, req)

	// 2. Approved signals
	signals, err := a.signals.ListSignals(ctx, proto.SignalStatus_SIGNAL_STATUS_APPROVED, 200, 0)
	if err != nil {
		signals = nil
	}
	ctxObj.AvailableSignals = signalsToCards(signals, req)

	// 3. Approved models
	models, err := a.models.ListModels(ctx, proto.ModelStatus_MODEL_STATUS_APPROVED, 200, 0)
	if err != nil {
		models = nil
	}
	ctxObj.AvailableModels = modelsToCards(models, req)

	return ctxObj, nil
}

// ── Conversion helpers ──

func factorsToCards(factors []*proto.ResearchFactor, req *proto.AssembleContextRequest) []*proto.FactorCard {
	cards := make([]*proto.FactorCard, 0, len(factors))
	for _, f := range factors {
		if f == nil {
			continue
		}
		cards = append(cards, &proto.FactorCard{
			FactorId:  f.FactorId,
			Category:  f.Category,
			Formula:   f.SpecJson,
			Horizon:   req.GetTimeframe(),
			Kind:      proto.FactorKind_FACTOR_KIND_TIME_SERIES, // stub
			Rationale: "auto-approved factor",
		})
	}
	return cards
}

func signalsToCards(signals []*proto.ResearchSignal, req *proto.AssembleContextRequest) []*proto.SignalCard {
	cards := make([]*proto.SignalCard, 0, len(signals))
	for _, s := range signals {
		if s == nil {
			continue
		}
		horizon := ""
		if s.Spec != nil {
			horizon = s.Spec.Horizon
		}
		cards = append(cards, &proto.SignalCard{
			SignalId:     s.SignalId,
			BaseFactorId: s.BaseFactorId,
			Rule:         signalSpecToRule(s.Spec),
			Horizon:      horizon,
		})
	}
	return cards
}

func signalSpecToRule(spec *proto.SignalSpec) string {
	if spec == nil {
		return ""
	}
	return spec.Rule
}

func modelsToCards(models []*proto.ResearchModel, req *proto.AssembleContextRequest) []*proto.ModelCard {
	cards := make([]*proto.ModelCard, 0, len(models))
	for _, m := range models {
		if m == nil {
			continue
		}
		cards = append(cards, &proto.ModelCard{
			ModelId:            m.ModelId,
			Version:            "",
			Type:               proto.ModelType_MODEL_TYPE_UNSPECIFIED,
			FeatureSet:         nil,
			PerformanceSummary: "",
		})
	}
	return cards
}

func defaultIndicatorsWhitelist() []string {
	return []string{
		"SMA", "EMA", "RSI", "MACD", "BB", "ATR", "ADX", "OBV", "STOCH",
	}
}

func defaultEvaluationMetrics() []string {
	return []string{
		"sharpe_ratio", "max_drawdown", "calmar_ratio",
		"win_rate", "profit_factor", "sortino_ratio",
	}
}
