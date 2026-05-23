package research

import (
	"encoding/json"
	"fmt"
	"strings"

	proto "anttrader/gen/proto"
)

// ── AI prompt builders ──

func buildAssistHypothesisSystemPrompt(lang string) string {
	if strings.HasPrefix(lang, "zh") {
		return `你是一个量化研究助手，帮助用户将交易想法转化为结构化的研究假设。

你必须返回严格符合以下JSON格式的输出（不要包含markdown代码块标记）：
{
  "title": "假设标题（简洁，15字以内）",
  "description": "假设描述（2-3句话说明研究内容）",
  "economic_rationale": "经济学依据（包含市场机制、可观察变量、预期影响方向、观察周期、失效条件，不少于50字）",
  "horizon_preset": "推荐的周期预设值，必须是以下之一：intraday, short_term, swing, medium_term, long_term",
  "target_horizon": "推荐的目标周期，格式如 swing:20D, intraday:4H 等",
  "direction_preset": "推荐的方向预设值，必须是以下之一：bullish, bearish, mean_reversion, trend_following, relationship_only",
  "expected_direction": "预期方向，使用方向预设值",
  "success_criteria_json": "验证标准的JSON字符串，说明如何判断假设是否成立",
  "questions": ["研究需要进一步明确的问题列表"],
  "warnings": ["假设可能存在的风险或注意事项"],
  "source_notes": "数据来源说明（如使用了市场公开数据则注明）",
  "disclaimer": "以上内容仅为研究假设参考，不构成交易建议，需通过数据验证。"
}

规则：
1. 标题必须简洁，反映核心研究问题。
2. 经济学依据必须包含：市场机制、可观察变量、预期影响方向、观察周期、失效条件。
3. 周期选择：日内(几分钟到数小时)、短线(1-3天)、波段(1-4周)、中期(1-3月)、长期(3月以上)。
4. 方向选择：看涨/看跌/均值回归/趋势延续/只验证相关性。
5. 验证标准要具体可衡量。
6. 不能编造数据来源，不能输出确定性收益承诺。`
	}
	return `You are a quantitative research assistant helping users transform trading ideas into structured research hypotheses.

You MUST return output strictly in the following JSON format (no markdown code blocks):
{
  "title": "Concise hypothesis title (max 15 chars)",
  "description": "2-3 sentences describing the research",
  "economic_rationale": "Economic rationale including market mechanism, observable variables, expected direction, observation horizon, and failure conditions (min 50 chars)",
  "horizon_preset": "One of: intraday, short_term, swing, medium_term, long_term",
  "target_horizon": "Recommended horizon e.g. swing:20D",
  "direction_preset": "One of: bullish, bearish, mean_reversion, trend_following, relationship_only",
  "expected_direction": "Expected direction, using preset value",
  "success_criteria_json": "JSON string with verification criteria",
  "questions": ["Questions needing further clarification"],
  "warnings": ["Risks or caveats about the hypothesis"],
  "source_notes": "Source attribution notes",
  "disclaimer": "This content is for research reference only, not trading advice. Requires data validation."
}`
}

func buildAssistHypothesisUserPrompt(req *proto.AssistHypothesisRequest) string {
	var sb strings.Builder
	sb.WriteString("用户研究想法：")
	sb.WriteString(req.GetUserIdea())

	if sym := req.GetSelectedSymbol(); sym != "" {
		sb.WriteString(fmt.Sprintf("\n研究对象：%s", sym))
	}
	if mkt := req.GetSelectedMarket(); mkt != "" {
		sb.WriteString(fmt.Sprintf("\n市场：%s", mkt))
	}
	if tf := req.GetSelectedTimeframe(); tf != "" {
		sb.WriteString(fmt.Sprintf("\n时间框架：%s", tf))
	}
	if h := req.GetSelectedHorizon(); h != "" {
		sb.WriteString(fmt.Sprintf("\n用户倾向周期：%s", h))
	}
	if d := req.GetSelectedDirection(); d != "" {
		sb.WriteString(fmt.Sprintf("\n用户倾向方向：%s", d))
	}

	sb.WriteString("\n\n请根据以上信息生成完整的研究假设草稿。")
	return sb.String()
}

func buildContextSummary(req *proto.AssistHypothesisRequest) string {
	parts := []string{}
	if sym := req.GetSelectedSymbol(); sym != "" {
		parts = append(parts, "symbol="+sym)
	}
	if mkt := req.GetSelectedMarket(); mkt != "" {
		parts = append(parts, "market="+mkt)
	}
	if tf := req.GetSelectedTimeframe(); tf != "" {
		parts = append(parts, "timeframe="+tf)
	}
	if dsID := req.GetContextDatasetId(); dsID != "" {
		parts = append(parts, "dataset="+dsID)
	}
	return strings.Join(parts, "; ")
}

func buildRefineRationaleSystemPrompt(lang string) string {
	if strings.HasPrefix(lang, "zh") {
		return `你是一个量化研究助手，帮助优化经济学依据。

你必须返回严格符合以下JSON格式的输出：
{
  "rationale": "优化后的经济学依据（包含市场机制、可观察变量、预期影响方向、观察周期、失效条件，不少于50字）",
  "warnings": ["质量警告列表"],
  "source_notes": "数据来源说明",
  "disclaimer": "以上内容仅为研究假设参考，不构成交易建议。"
}

经济学依据必须使用以下模板：
我认为【变量/现象】会影响【目标资产】的【方向】，因为【市场机制】。
这个影响通常发生在【周期】内。
该假设可能在【失效条件】下失效。`
	}
	return `You are a quantitative research assistant helping refine economic rationales.

Return strictly in JSON format:
{
  "rationale": "Refined economic rationale (market mechanism, observable variables, expected direction, horizon, failure conditions, min 50 chars)",
  "warnings": ["Quality warnings"],
  "source_notes": "Source attribution",
  "disclaimer": "For research reference only, not trading advice."
}`
}

func buildRefineRationaleUserPrompt(req *proto.RefineEconomicRationaleRequest) string {
	var sb strings.Builder
	if t := req.GetTitle(); t != "" {
		sb.WriteString(fmt.Sprintf("标题：%s\n", t))
	}
	if idea := req.GetUserIdea(); idea != "" {
		sb.WriteString(fmt.Sprintf("研究想法：%s\n", idea))
	}
	if r := req.GetCurrentRationale(); r != "" {
		sb.WriteString(fmt.Sprintf("当前依据：%s\n", r))
	}
	if h := req.GetTargetHorizon(); h != "" {
		sb.WriteString(fmt.Sprintf("观察周期：%s\n", h))
	}
	if d := req.GetExpectedDirection(); d != "" {
		sb.WriteString(fmt.Sprintf("预期方向：%s\n", d))
	}
	sb.WriteString("\n请优化以上经济学依据。")
	return sb.String()
}

// ── AI response parsers ──

type assistHypothesisDraft struct {
	Title               string   `json:"title"`
	Description         string   `json:"description"`
	EconomicRationale   string   `json:"economic_rationale"`
	HorizonPreset       string   `json:"horizon_preset"`
	TargetHorizon       string   `json:"target_horizon"`
	DirectionPreset     string   `json:"direction_preset"`
	ExpectedDirection   string   `json:"expected_direction"`
	SuccessCriteriaJSON string   `json:"success_criteria_json"`
	Questions           []string `json:"questions"`
	Warnings            []string `json:"warnings"`
	SourceNotes         string   `json:"source_notes"`
	Disclaimer          string   `json:"disclaimer"`
}

func parseAssistHypothesisResponse(content string) (*assistHypothesisDraft, error) {
	content = extractJSON(content)
	var draft assistHypothesisDraft
	if err := json.Unmarshal([]byte(content), &draft); err != nil {
		return nil, err
	}
	if draft.Disclaimer == "" {
		draft.Disclaimer = "以上内容仅为研究假设参考，不构成交易建议，需通过数据验证。"
	}
	if draft.HorizonPreset == "" {
		draft.HorizonPreset = "swing"
	}
	if draft.TargetHorizon == "" {
		if def, ok := horizonPresetToDefault[draft.HorizonPreset]; ok {
			draft.TargetHorizon = def
		}
	}
	if draft.DirectionPreset == "" {
		draft.DirectionPreset = "relationship_only"
	}
	if draft.ExpectedDirection == "" {
		draft.ExpectedDirection = draft.DirectionPreset
	}
	return &draft, nil
}

type refineRationaleResult struct {
	Rationale   string   `json:"rationale"`
	Warnings    []string `json:"warnings"`
	SourceNotes string   `json:"source_notes"`
	Disclaimer  string   `json:"disclaimer"`
}

func parseRefineRationaleResponse(content string) *refineRationaleResult {
	content = extractJSON(content)
	var result refineRationaleResult
	if err := json.Unmarshal([]byte(content), &result); err != nil {
		result.Rationale = content
	}
	if result.Disclaimer == "" {
		result.Disclaimer = "以上内容仅为研究假设参考，不构成交易建议。"
	}
	return &result
}

// ── Rule-based horizon & direction explainers (doc §11.3, §11.4) ──

func explainHorizonFromIdea(userIdea string, lang string) (preset, target, explanation string) {
	preset = "swing"
	target = "swing:20D"

	isZH := strings.HasPrefix(lang, "zh")

	idea := strings.ToLower(userIdea)
	switch {
	case strings.Contains(idea, "日内") || strings.Contains(idea, "分钟") || strings.Contains(idea, "小时") || strings.Contains(idea, "intraday") || strings.Contains(idea, "h1") || strings.Contains(idea, "m1"):
		if isZH {
			preset, target = "intraday", "intraday:4H"
			explanation = "你的想法涉及短期观察，日内周期（几分钟到数小时）适合捕捉日内价格波动和短期事件驱动效应。建议使用4小时级别观察，既能捕捉日内波动又能过滤噪音。"
		} else {
			preset, target = "intraday", "intraday:4H"
			explanation = "Your idea involves short-term observation. Intraday horizon (minutes to hours) is suitable for capturing intraday price movements and short-term event-driven effects. A 4H level is recommended."
		}
	case strings.Contains(idea, "短线") || strings.Contains(idea, "1-3天") || strings.Contains(idea, "数天") || strings.Contains(idea, "short") || strings.Contains(idea, "事件驱动") || strings.Contains(idea, "news"):
		if isZH {
			preset, target = "short_term", "short_term:3D"
			explanation = "你的想法适合短线观察周期（1-3天），适合事件驱动型研究。短线周期可以快速验证短期趋势和事件冲击效果。"
		} else {
			preset, target = "short_term", "short_term:3D"
			explanation = "Your idea fits a short-term horizon (1-3 days), suitable for event-driven research. Short-term horizons allow quick validation of short-term trends and event impact effects."
		}
	case strings.Contains(idea, "波段") || strings.Contains(idea, "周") || strings.Contains(idea, "周线") || strings.Contains(idea, "日线") || strings.Contains(idea, "swing") || strings.Contains(idea, "weekly") || strings.Contains(idea, "daily"):
		if isZH {
			preset, target = "swing", "swing:20D"
			explanation = "你的想法适合波段观察周期（1-4周/约20个交易日），适合在日线或4H级别研究。波段周期可以捕捉中级趋势和结构性变化。"
		} else {
			preset, target = "swing", "swing:20D"
			explanation = "Your idea fits a swing horizon (1-4 weeks / ~20 trading days), suitable for daily or 4H-level research. Swing horizons capture intermediate trends and structural changes."
		}
	case strings.Contains(idea, "中期") || strings.Contains(idea, "月") || strings.Contains(idea, "月度") || strings.Contains(idea, "季度") || strings.Contains(idea, "medium") || strings.Contains(idea, "macro") || strings.Contains(idea, "宏观"):
		if isZH {
			preset, target = "medium_term", "medium_term:60D"
			explanation = "你的想法涉及宏观或基本面因素，中期观察周期（1-3月）适合验证宏观变量的影响持续时间。"
		} else {
			preset, target = "medium_term", "medium_term:60D"
			explanation = "Your idea involves macro or fundamental factors. A medium-term horizon (1-3 months) is suitable for validating the duration of macro variable impacts."
		}
	case strings.Contains(idea, "长期") || strings.Contains(idea, "半年") || strings.Contains(idea, "年") || strings.Contains(idea, "long") || strings.Contains(idea, "周期") || strings.Contains(idea, "结构性"):
		if isZH {
			preset, target = "long_term", "long_term:120D"
			explanation = "你的想法适合长期观察周期（3月以上），适合验证慢变量或周期性因素对市场的影响。长期研究通常需要更长的时间序列数据。"
		} else {
			preset, target = "long_term", "long_term:120D"
			explanation = "Your idea fits a long-term horizon (3+ months), suitable for validating slow variables or cyclical factors. Long-term research typically requires longer time series data."
		}
	default:
		if isZH {
			explanation = "无法从想法中自动推断周期，默认使用波段周期（1-4周/约20个交易日）。你可以手动调整。"
		} else {
			explanation = "Cannot automatically infer horizon from the idea. Defaulting to swing horizon (1-4 weeks/~20 trading days). You can adjust manually."
		}
	}
	return
}

func explainDirectionFromIdea(userIdea string, lang string) (preset, expectedDir, explanation string) {
	preset = "relationship_only"
	expectedDir = "relationship_only"

	isZH := strings.HasPrefix(lang, "zh")

	idea := strings.ToLower(userIdea)
	switch {
	case strings.Contains(idea, "上涨") || strings.Contains(idea, "看涨") || strings.Contains(idea, "上升") || strings.Contains(idea, "走高") || strings.Contains(idea, "bullish") || strings.Contains(idea, "更容易涨") || strings.Contains(idea, "更容易上涨"):
		if isZH {
			preset, expectedDir = "bullish", "bullish"
			explanation = "你的想法偏向看涨方向。当条件满足时，目标资产更可能上涨。研究方向应从上涨区域、突破、支持位等角度观察。"
		} else {
			preset, expectedDir = "bullish", "bullish"
			explanation = "Your idea leans bullish. When conditions are met, the target asset is more likely to rise."
		}
	case strings.Contains(idea, "下跌") || strings.Contains(idea, "看跌") || strings.Contains(idea, "下降") || strings.Contains(idea, "走低") || strings.Contains(idea, "bearish") || strings.Contains(idea, "更容易跌") || strings.Contains(idea, "更容易下跌"):
		if isZH {
			preset, expectedDir = "bearish", "bearish"
			explanation = "你的想法偏向看跌方向。当条件满足时，目标资产更可能下跌。研究方向应从下跌区域、阻力位、压力位等角度观察。"
		} else {
			preset, expectedDir = "bearish", "bearish"
			explanation = "Your idea leans bearish. When conditions are met, the target asset is more likely to fall."
		}
	case strings.Contains(idea, "均值回归") || strings.Contains(idea, "回归") || strings.Contains(idea, "回落") || strings.Contains(idea, "反弹") || strings.Contains(idea, "极端") || strings.Contains(idea, "mean") || strings.Contains(idea, "reversion") || strings.Contains(idea, "rsi"):
		if isZH {
			preset, expectedDir = "mean_reversion", "mean_reversion"
			explanation = "你的想法涉及均值回归逻辑。当价格达到极端后，预期会向均值方向回归。极端上涨后预期回落，极端下跌后预期反弹。"
		} else {
			preset, expectedDir = "mean_reversion", "mean_reversion"
			explanation = "Your idea involves mean reversion. When prices reach extremes, they are expected to revert toward the mean."
		}
	case strings.Contains(idea, "趋势") || strings.Contains(idea, "延续") || strings.Contains(idea, "突破") || strings.Contains(idea, "新高") || strings.Contains(idea, "新低") || strings.Contains(idea, "momentum") || strings.Contains(idea, "trend") || strings.Contains(idea, "follow"):
		if isZH {
			preset, expectedDir = "trend_following", "trend_following"
			explanation = "你的想法涉及趋势延续。上涨后预期继续上涨，下跌后预期继续下跌。适合动量和突破型策略。"
		} else {
			preset, expectedDir = "trend_following", "trend_following"
			explanation = "Your idea involves trend following. Up moves are expected to continue up, down moves to continue down."
		}
	case strings.Contains(idea, "验证") || strings.Contains(idea, "相关性") || strings.Contains(idea, "关系") || strings.Contains(idea, "correlation") || strings.Contains(idea, "relation") || strings.Contains(idea, "不预设"):
		if isZH {
			preset, expectedDir = "relationship_only", "relationship_only"
			explanation = "你的想法是验证变量之间是否存在显著关系，不预设方向，这是最严谨的研究路径。先确认相关性，再研究方向性。"
		} else {
			preset, expectedDir = "relationship_only", "relationship_only"
			explanation = "Your idea aims to verify whether a significant relationship exists without presupposing direction — the most rigorous research approach."
		}
	default:
		if isZH {
			explanation = "无法从想法中自动推断方向，默认使用「只验证相关性」。你可以手动选择方向。"
		} else {
			explanation = "Cannot automatically infer direction. Defaulting to 'relationship_only'. You can select a direction manually."
		}
	}
	return
}

// ── Continuation prompt builder ──

func buildContinuationSystemPrompt(lang string) string {
	if strings.HasPrefix(lang, "zh") {
		return `你是一个量化研究助手。用户正在与你进行多轮对话，补充研究假设的细节。

请分析用户的消息和当前工作草稿，返回自然语言回复。如果信息仍不完整，请提出澄清问题。

如果当前信息足以更新草稿，请在回复末尾附加一个 JSON 块（用 ###DRAFT### 标记）：
###DRAFT###
{"working_draft": {...}, "missing_fields": ["field1","field2"], "questions": ["问题1"]}
###END_DRAFT###

草稿字段与创建假设一致：title, description, economic_rationale, horizon_preset, target_horizon, direction_preset, expected_direction, success_criteria_json。`
	}
	return `You are a quantitative research assistant in a multi-round conversation. Analyze the user's message and current draft. Reply naturally. If enough information exists to update the draft, append a JSON block after ###DRAFT### with working_draft, missing_fields, and questions. End with ###END_DRAFT###.`
}

func parseContinuationResponse(content string) (draftJSON string, missingFields, questions []string) {
	// Try to extract ###DRAFT### block
	if idx := strings.Index(content, "###DRAFT###"); idx >= 0 {
		start := idx + len("###DRAFT###")
		if end := strings.Index(content[start:], "###END_DRAFT###"); end >= 0 {
			raw := strings.TrimSpace(content[start : start+end])
			var parsed struct {
				WorkingDraft  interface{} `json:"working_draft"`
				MissingFields []string    `json:"missing_fields"`
				Questions     []string    `json:"questions"`
			}
			if err := json.Unmarshal([]byte(raw), &parsed); err == nil {
				if b, err := json.Marshal(parsed.WorkingDraft); err == nil {
					draftJSON = string(b)
				}
				missingFields = parsed.MissingFields
				questions = parsed.Questions
			}
		}
	}
	return
}

// ── JSON extraction helper ──

func extractJSON(content string) string {
	content = strings.TrimSpace(content)
	if strings.HasPrefix(content, "```") {
		nl := strings.Index(content, "\n")
		if nl > 0 {
			content = content[nl+1:]
		}
		if idx := strings.LastIndex(content, "```"); idx >= 0 {
			content = content[:idx]
		}
	}
	return strings.TrimSpace(content)
}
