package service

import (
	"encoding/json"
	"fmt"
	"math"
	"math/rand"
	"sort"
	"strings"
)

// ExperimentScoreFormulaVersion is persisted in candidate score_components for auditability.
const ExperimentScoreFormulaVersion = "exp-v2"

// InjectPythonParameters prepends a PARAMETERS dict assignment for the Python strategy sandbox.
func InjectPythonParameters(baseCode string, params map[string]any) string {
	b, _ := json.Marshal(params)
	header := fmt.Sprintf("# strategy experiment PARAMETERS (auto-injected)\nPARAMETERS = %s\n\n", string(b))
	return header + strings.TrimSpace(baseCode)
}

// BuildExperimentPythonCode merges JSON parameters into template source.
func BuildExperimentPythonCode(baseCode string, parametersJSON []byte) (string, error) {
	m := map[string]any{}
	if len(parametersJSON) > 0 && string(parametersJSON) != "null" {
		if err := json.Unmarshal(parametersJSON, &m); err != nil {
			return "", err
		}
	}
	return InjectPythonParameters(baseCode, m), nil
}

// ExpandParameterSpaceForExperiment expands JSON parameter_space into concrete combos (grid or random order).
func ExpandParameterSpaceForExperiment(space map[string]any, maxCandidates int, searchMethod string) []map[string]any {
	if maxCandidates <= 0 {
		maxCandidates = 12
	}
	combos := expandParameterSpaceGrid(space, maxCandidates)
	if strings.EqualFold(searchMethod, "random") && len(combos) > 1 {
		rand.Shuffle(len(combos), func(i, j int) { combos[i], combos[j] = combos[j], combos[i] })
	}
	return combos
}

func expandParameterSpaceGrid(space map[string]any, maxCandidates int) []map[string]any {
	if maxCandidates <= 0 {
		maxCandidates = 12
	}
	keys := make([]string, 0, len(space))
	for k := range space {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	if len(keys) == 0 {
		return []map[string]any{{}}
	}
	out := []map[string]any{{}}
	for _, key := range keys {
		values := normalizeParamValuesForExperiment(space[key])
		next := make([]map[string]any, 0, len(out)*imax(1, len(values)))
		for _, base := range out {
			for _, value := range values {
				row := map[string]any{}
				for k, v := range base {
					row[k] = v
				}
				row[key] = value
				next = append(next, row)
				if len(next) >= maxCandidates {
					break
				}
			}
			if len(next) >= maxCandidates {
				break
			}
		}
		out = next
	}
	return out
}

func imax(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func normalizeParamValuesForExperiment(value any) []any {
	switch v := value.(type) {
	case []any:
		if len(v) > 0 {
			return v
		}
	case map[string]any:
		if values, ok := v["values"].([]any); ok && len(values) > 0 {
			return values
		}
		if _, ok := v["min"]; ok {
			if _, ok := v["max"]; ok {
				return []any{v["min"], v["max"]}
			}
		}
	}
	return []any{value}
}

// ScoreFromBacktestMetrics maps backtest metrics + objective label into an overall 0–100 score and component map.
func ScoreFromBacktestMetrics(m *BacktestMetricsPython, objective string) (float64, map[string]any) {
	components := map[string]any{"score_version": ExperimentScoreFormulaVersion}
	if m == nil {
		components["note"] = "nil_metrics"
		return 0, components
	}
	sharpePart := clamp64((m.SharpeRatio+1.0)*28.0, 0, 100)
	dd := m.MaxDrawdown
	if dd > 0 {
		dd = -dd
	}
	ddPart := clamp64(100.0+dd*120.0, 0, 100)
	wrPart := clamp64(m.WinRate*100.0, 0, 100)
	pfPart := clamp64(m.ProfitFactor*22.0, 0, 100)
	retPart := clamp64(50.0+m.TotalReturn*180.0, 0, 100)
	components["sharpe_part"] = sharpePart
	components["drawdown_part"] = ddPart
	components["win_rate_part"] = wrPart
	components["profit_factor_part"] = pfPart
	components["return_part"] = retPart
	components["total_trades"] = float64(m.TotalTrades)

	wSharpe, wDD, wWR, wPF, wRet := 0.28, 0.22, 0.14, 0.14, 0.22
	obj := strings.ToLower(strings.TrimSpace(objective))
	switch obj {
	case "return", "returns", "profit":
		wSharpe, wDD, wWR, wPF, wRet = 0.15, 0.12, 0.10, 0.18, 0.45
	case "risk", "drawdown", "defensive":
		wSharpe, wDD, wWR, wPF, wRet = 0.22, 0.45, 0.12, 0.11, 0.10
	case "stability", "sharpe":
		wSharpe, wDD, wWR, wPF, wRet = 0.45, 0.25, 0.10, 0.10, 0.10
	}
	overall := sharpePart*wSharpe + ddPart*wDD + wrPart*wWR + pfPart*wPF + retPart*wRet
	if m.TotalTrades < 3 {
		overall *= 0.55
		components["sample_penalty"] = 0.55
	} else if m.TotalTrades < 8 {
		overall *= 0.85
		components["sample_penalty"] = 0.85
	} else {
		components["sample_penalty"] = 1.0
	}
	overall = math.Round(clamp64(overall, 0, 100)*10) / 10
	return overall, components
}

func clamp64(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

// GradeFromScore maps overall score to A/B/C/D.
func GradeFromScore(score float64) string {
	switch {
	case score >= 78:
		return "A"
	case score >= 62:
		return "B"
	case score >= 45:
		return "C"
	default:
		return "D"
	}
}

// RegimeFitQDStyle maps detected regime + backtest component scores into a 0–100 regime fit (QuantDinger-style).
// Uses AntTrader score_components keys produced by ScoreFromBacktestMetrics.
func RegimeFitQDStyle(regime string, components map[string]any) float64 {
	regime = strings.ToLower(strings.TrimSpace(regime))
	if regime == "" {
		return 50.0
	}
	sharpe := scoreComponentFloat(components, "sharpe_part")
	ret := scoreComponentFloat(components, "return_part")
	win := scoreComponentFloat(components, "win_rate_part")
	dd := scoreComponentFloat(components, "drawdown_part")
	pf := scoreComponentFloat(components, "profit_factor_part")
	switch regime {
	case "trend_up", "trend_down":
		return math.Round(math.Min(100.0, sharpe*0.5+ret*0.5)*100) / 100
	case "range":
		// QD uses winRate + stability; use sharpe_part as a stability proxy when equity monotonicity is unavailable.
		return math.Round(math.Min(100.0, win*0.6+sharpe*0.4)*100) / 100
	case "high_volatility":
		return math.Round(math.Min(100.0, dd*0.6+pf*0.4)*100) / 100
	default:
		return math.Round(math.Min(100.0, sharpe*0.5+win*0.5)*100) / 100
	}
}

func scoreComponentFloat(components map[string]any, key string) float64 {
	if components == nil {
		return 0
	}
	v, ok := components[key]
	if !ok || v == nil {
		return 0
	}
	switch t := v.(type) {
	case float64:
		return t
	case float32:
		return float64(t)
	case int:
		return float64(t)
	case int64:
		return float64(t)
	default:
		return 0
	}
}

// BlendExperimentOverall combines primary backtest score with regime fit (QD overall: 0.88 / 0.12).
func BlendExperimentOverall(primaryScore, regimeFit float64) float64 {
	v := primaryScore*0.88 + regimeFit*0.12
	return math.Round(clamp64(v, 0, 100)*10) / 10
}

// RegimeFitFromParams combines optional market regime JSON with parameter map (same heuristics as legacy connect scoring).
func RegimeFitFromParams(params map[string]any, marketRegimeRefJSON string, baseScore float64) float64 {
	if strings.TrimSpace(marketRegimeRefJSON) == "" {
		return math.Round(baseScore*0.55*100) / 100
	}
	var ctx struct {
		Regime           string   `json:"regime"`
		Confidence       float64  `json:"confidence"`
		StrategyFamilies []string `json:"strategyFamilies"`
	}
	_ = json.Unmarshal([]byte(marketRegimeRefJSON), &ctx)
	if ctx.Regime == "" {
		return math.Round(baseScore*0.55*100) / 100
	}
	trendBias := 0.0
	for key, value := range params {
		kl := strings.ToLower(key)
		if !strings.Contains(kl, "period") && !strings.Contains(kl, "fast") && !strings.Contains(kl, "slow") && !strings.Contains(kl, "ma") && !strings.Contains(kl, "lookback") {
			continue
		}
		switch v := value.(type) {
		case float64:
			if v >= 20 {
				trendBias += 15
			} else if v >= 10 {
				trendBias += 5
			} else {
				trendBias -= 10
			}
		}
	}
	if trendBias > 30 {
		trendBias = 30
	}
	if trendBias < -30 {
		trendBias = -30
	}
	baseFit := baseScore * 0.55
	switch ctx.Regime {
	case "trend_up", "trend_down":
		baseFit += trendBias * 0.4
	case "high_volatility":
		if trendBias > 15 || trendBias < -15 {
			baseFit -= 5
		}
	case "range":
		baseFit -= trendBias * 0.4
	}
	if ctx.Confidence > 0 && ctx.Confidence <= 1 {
		baseFit = baseFit*0.65 + ctx.Confidence*100*0.35
	}
	return math.Round(clamp64(baseFit, 0, 100)*100) / 100
}
