package regime

import (
	"math"

	"anttrader/internal/repository"
)

// DetectRegimeFeatures classifies market regime using configurable thresholds and
// the same built-in indicator bundle as Connect DetectMarketRegime.
func DetectRegimeFeatures(klines []Bar, cfg repository.RegimeConfig) (string, float64, map[string]any) {
	if len(klines) == 0 {
		return "", 0, map[string]any{}
	}
	first := klines[0].ClosePrice
	last := klines[len(klines)-1].ClosePrice
	if first <= 0 {
		first = klines[0].OpenPrice
	}
	trendReturn := 0.0
	if first > 0 {
		trendReturn = (last - first) / first
	}
	var sumAbs, sumSq, avgRange float64
	prev := klines[0].ClosePrice
	for i := 1; i < len(klines); i++ {
		ret := 0.0
		if prev > 0 {
			ret = (klines[i].ClosePrice - prev) / prev
		}
		sumAbs += math.Abs(ret)
		sumSq += ret * ret
		if klines[i].ClosePrice > 0 {
			avgRange += (klines[i].HighPrice - klines[i].LowPrice) / klines[i].ClosePrice
		}
		prev = klines[i].ClosePrice
	}
	n := float64(len(klines) - 1)
	volatility := math.Sqrt(sumSq / math.Max(n, 1))
	efficiency := math.Abs(trendReturn) / math.Max(sumAbs, 0.000001)
	avgRange = avgRange / math.Max(n, 1)

	regime := "range"
	if efficiency > cfg.TrendEfficiencyThreshold && math.Abs(trendReturn) > cfg.TrendReturnThreshold {
		if trendReturn > 0 {
			regime = "trend_up"
		} else {
			regime = "trend_down"
		}
	} else if volatility > cfg.HighVolatilityThreshold || avgRange > cfg.AverageRangeThreshold {
		regime = "high_volatility"
	}
	confidence := math.Min(cfg.ConfidenceCap, cfg.ConfidenceBase+efficiency*cfg.ConfidenceEfficiencyWeight+math.Min(volatility*cfg.ConfidenceVolatilityWeight, 0.2))

	indicators := computeBuiltinIndicators(klines)

	features := map[string]any{
		"trend_return":         trendReturn,
		"volatility":           volatility,
		"efficiency_ratio":     efficiency,
		"average_range":        avgRange,
		"sample_size":          len(klines),
		"adx":                  indicators.ADX,
		"atr":                  indicators.ATR,
		"atr_percent":          indicators.ATRPercent,
		"rsi":                  indicators.RSI,
		"bollinger_bandwidth":  indicators.BollingerBandwidth,
		"bollinger_percent_b":  indicators.BollingerPercentB,
		"macd_line":            indicators.MACDLine,
		"macd_signal":          indicators.MACDSignal,
		"macd_histogram":       indicators.MACDHistogram,
		"cci":                  indicators.CCI,
		"obv_trend":            indicators.OBVTrend,
		"ma_trend_5":           indicators.MATrend5,
		"ma_trend_10":          indicators.MATrend10,
		"ma_trend_20":          indicators.MATrend20,
		"keltner_width":        indicators.KeltnerWidth,
		"support_proximity":    indicators.SupportProximity,
		"resistance_proximity": indicators.ResistanceProximity,
		"pivot_count":          indicators.PivotCount,
		"volume_ratio":         indicators.VolumeRatio,
	}
	return regime, confidence, features
}

// StrategyFamilies returns suggested strategy family tags for a regime label.
func StrategyFamilies(regime string) []string {
	switch regime {
	case "trend_up", "trend_down":
		return []string{"trend_following", "breakout"}
	case "high_volatility":
		return []string{"volatility_filter", "mean_reversion_light"}
	default:
		return []string{"mean_reversion", "range_breakout"}
	}
}
