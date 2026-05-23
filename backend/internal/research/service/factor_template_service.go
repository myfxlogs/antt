package research

import (
	proto "anttrader/gen/proto"
)

// ── Formula template service ──

// factorTemplate defines a pre-built factor template.
type factorTemplate struct {
	ID              string
	NameKey         string // i18n key prefix
	Formula         string
	ExplanationKey  string // i18n key prefix
	DefaultKind     proto.FactorKind
	DefaultCategory string
	DefaultHorizon  string
	DefaultParams   string
}

var builtinFactorTemplates = []factorTemplate{
	{
		ID: "mom_20", NameKey: "research.factor.template.mom20.name",
		Formula: "return(close, 20)", ExplanationKey: "research.factor.template.mom20.desc",
		DefaultKind: proto.FactorKind_FACTOR_KIND_TIME_SERIES, DefaultCategory: "momentum",
		DefaultHorizon: "20BARS", DefaultParams: `{"window":20,"field":"close"}`,
	},
	{
		ID: "rev_5", NameKey: "research.factor.template.rev5.name",
		Formula: "-return(close, 5)", ExplanationKey: "research.factor.template.rev5.desc",
		DefaultKind: proto.FactorKind_FACTOR_KIND_TIME_SERIES, DefaultCategory: "momentum",
		DefaultHorizon: "5BARS", DefaultParams: `{"window":5,"field":"close"}`,
	},
	{
		ID: "vol_20", NameKey: "research.factor.template.vol20.name",
		Formula: "std(return(close, 1), 20)", ExplanationKey: "research.factor.template.vol20.desc",
		DefaultKind: proto.FactorKind_FACTOR_KIND_TIME_SERIES, DefaultCategory: "volatility",
		DefaultHorizon: "20BARS", DefaultParams: `{"window":20,"field":"close"}`,
	},
	{
		ID: "atr_pct_14", NameKey: "research.factor.template.atrPct.name",
		Formula: "atr(14) / close", ExplanationKey: "research.factor.template.atrPct.desc",
		DefaultKind: proto.FactorKind_FACTOR_KIND_TIME_SERIES, DefaultCategory: "volatility",
		DefaultHorizon: "14BARS", DefaultParams: `{"window":14}`,
	},
	{
		ID: "rsi_dev_14", NameKey: "research.factor.template.rsiDev.name",
		Formula: "rsi(14) - 50", ExplanationKey: "research.factor.template.rsiDev.desc",
		DefaultKind: proto.FactorKind_FACTOR_KIND_TIME_SERIES, DefaultCategory: "technical",
		DefaultHorizon: "14BARS", DefaultParams: `{"window":14}`,
	},
	{
		ID: "ma_dev_20", NameKey: "research.factor.template.maDev.name",
		Formula: "close / sma(close, 20) - 1", ExplanationKey: "research.factor.template.maDev.desc",
		DefaultKind: proto.FactorKind_FACTOR_KIND_TIME_SERIES, DefaultCategory: "technical",
		DefaultHorizon: "20BARS", DefaultParams: `{"window":20,"field":"close"}`,
	},
	{
		ID: "xs_mom_20", NameKey: "research.factor.template.xsMom.name",
		Formula: "rank(return(close, 20))", ExplanationKey: "research.factor.template.xsMom.desc",
		DefaultKind: proto.FactorKind_FACTOR_KIND_CROSS_SECTION, DefaultCategory: "cross_sectional",
		DefaultHorizon: "20BARS", DefaultParams: `{"window":20,"field":"close"}`,
	},
}

// ListFactorTemplates returns all built-in formula templates as proto messages.
func ListFactorTemplates() []*proto.FormulaTemplate {
	out := make([]*proto.FormulaTemplate, 0, len(builtinFactorTemplates))
	for _, t := range builtinFactorTemplates {
		out = append(out, &proto.FormulaTemplate{
			Id:               t.ID,
			Name:             t.NameKey,
			Formula:          t.Formula,
			Explanation:      t.ExplanationKey,
			DefaultKind:      t.DefaultKind,
			DefaultCategory:  t.DefaultCategory,
			DefaultHorizon:   t.DefaultHorizon,
			DefaultParamsJson: t.DefaultParams,
		})
	}
	return out
}

// GetTemplateByID returns a specific template by its ID.
func GetTemplateByID(id string) *proto.FormulaTemplate {
	for _, t := range ListFactorTemplates() {
		if t.Id == id {
			return t
		}
	}
	return nil
}
