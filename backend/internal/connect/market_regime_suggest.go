package connect

import "sort"

// indicatorDescriptions maps indicator JSON keys to human-readable descriptions.
var indicatorDescriptions = map[string]string{
	"adx":                  "ADX 趋势强度：< 20 无趋势，20-25 弱趋势，25+ 强趋势。适合趋势跟踪策略判断",
	"atr":                  "ATR 平均真实波幅：衡量绝对波动幅度，值越大波动越剧烈",
	"atr_percent":          "ATR 百分比：ATR 占价格比例，用于跨品种比较波动",
	"rsi":                  "RSI 相对强弱：> 70 超买，< 30 超卖。均值回归策略常用参考",
	"bollinger_bandwidth":  "布林带宽度：带宽扩大 = 波动加大，收窄 = 突破前兆",
	"bollinger_percent_b":  "布林 %B：价格在带内位置，> 1 突破上轨，< 0 突破下轨",
	"macd_line":            "MACD 快线：趋势方向与强度，上穿零轴看多，下穿看空",
	"macd_signal":          "MACD 信号线：与快线交叉产生买卖信号",
	"macd_histogram":       "MACD 柱：柱状图正值扩大 = 多头加速，负值收窄 = 空头减速",
	"cci":                  "CCI 商品通道指数：> 100 超买，< -100 超卖，趋势市中更灵敏",
	"obv_trend":            "OBV 能量潮趋势：> 1 资金流入，< 1 资金流出，用于量价确认",
	"ma_trend_5":           "MA5 偏离：短期均线偏离度，> 1 价格在均线上方",
	"ma_trend_10":          "MA10 偏离：中期均线偏离度",
	"ma_trend_20":          "MA20 偏离：长期均线偏离度，常用于趋势判断",
	"keltner_width":        "肯特纳通道宽度：类似布林带但基于 ATR，波动率度量",
	"support_proximity":    "支撑位距离：当前价/近期低点，接近 1 = 接近支撑",
	"resistance_proximity": "阻力位距离：当前价/近期高点，接近 1 = 接近阻力",
	"pivot_count":          "转折点数量：近期高低点数量，越多说明震荡越频繁",
	"volume_ratio":         "量比：近期均量/远期均量，> 1 放量，< 1 缩量",
}

// suggestIndicators returns recommended indicator groups for a natural language query.
// This is a rule-based fallback when LLM is unavailable.
func suggestIndicators(query string) []string {
	queryLower := ""
	for _, r := range query {
		if r >= 'A' && r <= 'Z' {
			queryLower += string(r + 32)
		} else {
			queryLower += string(r)
		}
	}

	suggestions := make(map[string]bool)

	if containsAny(queryLower, "趋势", "trend", "方向", "多空") {
		suggestions["adx"] = true
		suggestions["ma_trend_20"] = true
		suggestions["macd_line"] = true
		suggestions["macd_histogram"] = true
	}

	if containsAny(queryLower, "波动", "volatility", "震荡", "range", "振幅") {
		suggestions["atr"] = true
		suggestions["atr_percent"] = true
		suggestions["bollinger_bandwidth"] = true
		suggestions["keltner_width"] = true
	}

	if containsAny(queryLower, "超买", "超卖", "动量", "momentum", "rsi", "背离") {
		suggestions["rsi"] = true
		suggestions["cci"] = true
		suggestions["macd_line"] = true
	}

	if containsAny(queryLower, "成交量", "volume", "放量", "缩量", "资金") {
		suggestions["obv_trend"] = true
		suggestions["volume_ratio"] = true
	}

	if containsAny(queryLower, "支撑", "阻力", "support", "resistance", "突破", "breakout") {
		suggestions["support_proximity"] = true
		suggestions["resistance_proximity"] = true
		suggestions["bollinger_percent_b"] = true
		suggestions["pivot_count"] = true
	}

	if containsAny(queryLower, "均线", "ma", "moving average") {
		suggestions["ma_trend_5"] = true
		suggestions["ma_trend_10"] = true
		suggestions["ma_trend_20"] = true
	}

	if len(suggestions) == 0 {
		suggestions["adx"] = true
		suggestions["atr"] = true
		suggestions["rsi"] = true
		suggestions["ma_trend_20"] = true
		suggestions["bollinger_bandwidth"] = true
	}

	result := make([]string, 0, len(suggestions))
	for k := range suggestions {
		result = append(result, k)
	}
	sort.Strings(result)
	return result
}

func containsAny(s string, substrs ...string) bool {
	for _, sub := range substrs {
		for i := 0; i <= len(s)-len(sub); i++ {
			if s[i:i+len(sub)] == sub {
				return true
			}
		}
	}
	return false
}
