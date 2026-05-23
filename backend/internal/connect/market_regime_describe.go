package connect

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"connectrpc.com/connect"

	v1 "anttrader/gen/proto"
	"anttrader/internal/ai"
)

// DescribeMarketFeatures suggests built-in indicators based on a natural language query.
func (s *MarketRegimeService) DescribeMarketFeatures(ctx context.Context, req *connect.Request[v1.DescribeMarketFeaturesRequest]) (*connect.Response[v1.DescribeMarketFeaturesResponse], error) {
	query := strings.TrimSpace(req.Msg.GetQuery())
	if query == "" {
		return nil, connect.NewError(connect.CodeInvalidArgument, errors.New("query is required"))
	}

	// Try LLM-based recommendation first; fall back to keyword matching
	keys, llmSummary := s.tryLLMFeatureRecommendation(ctx, query)
	if len(keys) == 0 {
		keys = suggestIndicators(query)
	}

	indicators := make([]*v1.SuggestedIndicator, 0, len(keys))
	var names []string
	for _, key := range keys {
		desc := indicatorDescriptions[key]
		if desc == "" {
			desc = key
		}
		name := key
		for i, r := range desc {
			if r == '：' || r == ':' {
				name = desc[:i]
				break
			}
		}
		indicators = append(indicators, &v1.SuggestedIndicator{
			Key:         key,
			Name:        name,
			Description: desc,
			Reason:      buildSuggestionReason(key, query),
		})
		names = append(names, key)
	}

	summary := llmSummary
	if summary == "" {
		summary = fmt.Sprintf("根据您的需求，建议关注以下 %d 个内置指标：%s。这些指标已可在 Market Regime 检测中作为特征使用。", len(keys), strings.Join(names, "、"))
	}

	return connect.NewResponse(&v1.DescribeMarketFeaturesResponse{
		Indicators: indicators,
		Summary:    summary,
	}), nil
}

// tryLLMFeatureRecommendation attempts to get indicator recommendations from the
// user's configured AI provider. Returns indicator keys and a human-readable summary.
// Returns empty slices if LLM is unavailable or fails.
func (s *MarketRegimeService) tryLLMFeatureRecommendation(ctx context.Context, query string) (keys []string, summary string) {
	if s.aiCfgSvc == nil {
		return nil, ""
	}
	userID, err := getUserIDFromContext(ctx)
	if err != nil {
		return nil, ""
	}
	cfg, ok, cfgErr := s.aiCfgSvc.GetConfig(ctx, userID)
	if cfgErr != nil || !ok || cfg == nil || !cfg.Enabled {
		return nil, ""
	}
	provider, perr := s.aiCfgSvc.BuildProvider(cfg)
	if perr != nil {
		return nil, ""
	}

	// Build available indicators catalog for the prompt
	var indicatorCatalog strings.Builder
	for key, desc := range indicatorDescriptions {
		indicatorCatalog.WriteString(fmt.Sprintf("- %s: %s\n", key, desc))
	}

	systemPrompt := fmt.Sprintf(`你是一个金融技术指标推荐专家。根据用户的自然语言描述，从以下可用内置指标中选择 2-5 个最相关的指标。

可用指标列表：
%s

请严格按照以下 JSON 格式回复，不要包含其他文字：
{
  "indicators": ["key1", "key2", ...],
  "summary": "用中文简要说明为什么选择这些指标（1-2句话）"
}`, indicatorCatalog.String())

	messages := []ai.Message{
		{Role: "system", Content: systemPrompt},
		{Role: "user", Content: query},
	}

	llmCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	resp, chatErr := provider.Chat(llmCtx, messages)
	if chatErr != nil || resp == nil || strings.TrimSpace(resp.Content) == "" {
		return nil, ""
	}

	// Parse JSON response
	content := strings.TrimSpace(resp.Content)
	// Strip markdown code fences if present
	if strings.HasPrefix(content, "```") {
		content = strings.TrimPrefix(content, "```json")
		content = strings.TrimPrefix(content, "```")
		content = strings.TrimSuffix(content, "```")
		content = strings.TrimSpace(content)
	}

	type llmResponse struct {
		Indicators []string `json:"indicators"`
		Summary    string   `json:"summary"`
	}
	var parsed llmResponse
	if jsonErr := json.Unmarshal([]byte(content), &parsed); jsonErr != nil {
		return nil, ""
	}

	// Validate keys against known indicators
	validKeys := make([]string, 0, len(parsed.Indicators))
	for _, k := range parsed.Indicators {
		k = strings.TrimSpace(k)
		if _, ok := indicatorDescriptions[k]; ok {
			validKeys = append(validKeys, k)
		}
	}
	if len(validKeys) == 0 {
		return nil, ""
	}

	return validKeys, strings.TrimSpace(parsed.Summary)
}

func buildSuggestionReason(key, query string) string {
	reasons := map[string]string{
		"adx":                  "帮助判断趋势是否存在以及趋势强度",
		"atr":                  "衡量市场绝对波动幅度",
		"atr_percent":          "跨品种比较波动水平的标准化指标",
		"rsi":                  "识别超买超卖区域，辅助判断反转时机",
		"bollinger_bandwidth":  "波动率变化信号，带宽收窄常预示突破",
		"bollinger_percent_b":  "价格在布林带内的相对位置",
		"macd_line":            "多空方向与趋势动量",
		"macd_signal":          "与 MACD 快线交叉确认买卖信号",
		"macd_histogram":       "多空力量变化的直观展示",
		"cci":                  "比 RSI 更灵敏的短期超买超卖指标",
		"obv_trend":            "量价配合确认，辅助验证趋势真实性",
		"ma_trend_5":           "短期价格与均线关系，快速反应",
		"ma_trend_10":          "中期价格偏离度，过滤噪音",
		"ma_trend_20":          "长期趋势判断参考",
		"keltner_width":        "基于 ATR 的波动率评估",
		"support_proximity":    "判断价格是否接近关键支撑位",
		"resistance_proximity": "判断价格是否接近关键阻力位",
		"pivot_count":          "市场震荡频繁程度的量化指标",
		"volume_ratio":         "识别放量/缩量，辅助判断突破有效性",
	}
	if r, ok := reasons[key]; ok {
		return r
	}
	return "基于查询语义推荐"
}
