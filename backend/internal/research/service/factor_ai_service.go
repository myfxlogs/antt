package research

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/lib/pq"

	proto "anttrader/gen/proto"
	"anttrader/internal/ai"
	repo "anttrader/internal/research/repository"
	"anttrader/internal/service"
)

// FactorAIService handles AI-assisted factor creation.
type FactorAIService struct {
	convRepo  *repo.FactorAIConversationRepository
	traceRepo *repo.FactorAITraceRepository
	aiManager *ai.Manager
	aiCfgSvc  *service.AIConfigService
}

func NewFactorAIService(
	convRepo *repo.FactorAIConversationRepository,
	traceRepo *repo.FactorAITraceRepository,
	aiManager *ai.Manager,
	aiCfgSvc *service.AIConfigService,
) *FactorAIService {
	return &FactorAIService{
		convRepo: convRepo, traceRepo: traceRepo,
		aiManager: aiManager, aiCfgSvc: aiCfgSvc,
	}
}

func (s *FactorAIService) ResolveProvider(ctx context.Context, userID uuid.UUID) (ai.AIProvider, error) {
	if s.aiCfgSvc != nil {
		if p, err := s.aiCfgSvc.GetProviderByRole(ctx, userID, "default"); err == nil && p != nil {
			return p, nil
		}
	}
	if s.aiManager != nil {
		if p, err := s.aiManager.GetCurrentProvider(); err == nil && p != nil {
			return p, nil
		}
	}
	return nil, errors.New("no current provider set")
}

func factorChatStreamCollect(ctx context.Context, provider ai.AIProvider, messages []ai.Message) (string, error) {
	ch, err := provider.StreamChat(ctx, messages)
	if err != nil {
		return "", err
	}
	var sb strings.Builder
	for chunk := range ch {
		if chunk.Error != nil {
			return "", chunk.Error
		}
		sb.WriteString(chunk.Content)
		if chunk.Done {
			break
		}
	}
	return sb.String(), nil
}

func (s *FactorAIService) EnsureConversation(ctx context.Context, userID uuid.UUID, conversationID string) (string, error) {
	if conversationID != "" {
		conv, err := s.convRepo.GetByID(ctx, conversationID)
		if err != nil {
			return "", fmt.Errorf("conversation_id not found: %w", err)
		}
		if conv.OwnerID != userID {
			return "", errors.New("conversation does not belong to current user")
		}
		if conv.Status != "active" {
			return "", errors.New("conversation is not active")
		}
		return conversationID, nil
	}
	conv := &repo.FactorAIConversation{
		ConversationID:    "fac_" + uuid.New().String()[:8],
		OwnerID:           userID,
		Status:            "active",
		WorkingDraft:      json.RawMessage("{}"),
		LastMissingFields: pq.StringArray{},
		LastQuestions:     pq.StringArray{},
		LastWarnings:      pq.StringArray{},
		LastSourceNotes:   "",
	}
	if err := s.convRepo.Create(ctx, conv); err != nil {
		return "", fmt.Errorf("create conversation: %w", err)
	}
	return conv.ConversationID, nil
}

// ── AssistFactor ──

func (s *FactorAIService) AssistFactor(ctx context.Context, userID uuid.UUID, req *proto.AssistFactorRequest) (*proto.AssistFactorResponse, error) {
	provider, err := s.ResolveProvider(ctx, userID)
	if err != nil {
		return nil, errors.New("AI service not available")
	}
	userIdea := strings.TrimSpace(req.GetUserIdea())
	if userIdea == "" {
		return nil, errors.New("user_idea is required")
	}

	lang := req.GetLanguage()
	if lang == "" {
		lang = "zh-CN"
	}

	convID, err := s.EnsureConversation(ctx, userID, req.GetConversationId())
	if err != nil {
		return nil, err
	}
	turnID := "turn_" + uuid.New().String()[:8]

	systemPrompt := BuildFactorAssistSystemPrompt(lang)
	userPrompt := buildFactorAssistUserPrompt(req)

	messages := []ai.Message{
		{Role: "system", Content: systemPrompt},
		{Role: "user", Content: userPrompt},
	}

	responseContent, err := factorChatStreamCollect(ctx, provider, messages)
	if err != nil {
		return nil, fmt.Errorf("AI call failed: %w", err)
	}

	draft, questions, warnings := ParseFactorAssistResponse(responseContent)

	traceID := "trace_" + uuid.New().String()[:8]
	trace := &repo.FactorAITrace{
		TraceID:         traceID,
		OwnerID:         userID.String(),
		RequestType:     "AssistFactor",
		UserInput:       safeUTF8(userIdea),
		ContextSummary:  fmt.Sprintf("hyp=%s ds=%s", req.GetHypothesisId(), req.GetDatasetId()),
		ModelName:       provider.GetModelName(),
		ModelProvider:   provider.GetProviderName(),
		PromptVersion:   "1.0",
		ResponseSummary: safeUTF8(truncateStr(responseContent, 500)),
		SourceNotes:     safeUTF8(draft.GetSourceNotes()),
		Warnings:        pq.StringArray(draft.GetWarnings()),
		ConversationID:  convID,
		TurnID:          turnID,
	}
	if err := s.traceRepo.Create(ctx, trace); err != nil {
		return nil, fmt.Errorf("create AI trace: %w", err)
	}

	// Update conversation working draft
	UpdateConvDraft(ctx, s.convRepo, convID, draft, questions, warnings)

	return &proto.AssistFactorResponse{
		ConversationId:   convID,
		TurnId:           turnID,
		DraftId:          traceID,
		Draft:            draft,
		Questions:        questions,
		Warnings:         warnings,
		SourceNotes:      draft.GetSourceNotes(),
		Disclaimer:       "AI生成内容仅供参考，请根据自身研究判断使用。",
		AssistantTraceId: traceID,
	}, nil
}

// ── ContinueFactorConversation ──

func (s *FactorAIService) ContinueFactorConversation(ctx context.Context, userID uuid.UUID, req *proto.ContinueFactorConversationRequest) (*proto.ContinueFactorConversationResponse, error) {
	provider, err := s.ResolveProvider(ctx, userID)
	if err != nil {
		return nil, errors.New("AI service not available")
	}

	convID, err := s.EnsureConversation(ctx, userID, req.GetConversationId())
	if err != nil {
		return nil, err
	}
	turnID := "turn_" + uuid.New().String()[:8]

	systemPrompt := buildFactorContinuationSystemPrompt("zh-CN")
	userPrompt := req.GetUserMessage()

	// Include working draft context
	if conv, cerr := s.convRepo.GetByID(ctx, convID); cerr == nil && len(conv.WorkingDraft) > 2 {
		userPrompt += fmt.Sprintf("\n\n当前工作草稿：%s", string(conv.WorkingDraft))
	}

	messages := []ai.Message{
		{Role: "system", Content: systemPrompt},
		{Role: "user", Content: userPrompt},
	}

	responseContent, err := factorChatStreamCollect(ctx, provider, messages)
	if err != nil {
		return nil, fmt.Errorf("AI call failed: %w", err)
	}

	draft, questions, warnings := ParseFactorAssistResponse(responseContent)

	traceID := "trace_" + uuid.New().String()[:8]
	trace := &repo.FactorAITrace{
		TraceID:         traceID,
		OwnerID:         userID.String(),
		RequestType:     "ContinueFactorConversation",
		UserInput:       safeUTF8(req.GetUserMessage()),
		ContextSummary:  fmt.Sprintf("conv=%s", convID),
		ModelName:       provider.GetModelName(),
		ModelProvider:   provider.GetProviderName(),
		PromptVersion:   "1.0",
		ResponseSummary: safeUTF8(truncateStr(responseContent, 500)),
		ConversationID:  convID,
		TurnID:          turnID,
	}
	if err := s.traceRepo.Create(ctx, trace); err != nil {
		return nil, fmt.Errorf("create AI trace: %w", err)
	}

	UpdateConvDraft(ctx, s.convRepo, convID, draft, questions, warnings)

	return &proto.ContinueFactorConversationResponse{
		ConversationId:   convID,
		TurnId:           turnID,
		Draft:            draft,
		Questions:        questions,
		Warnings:         warnings,
		SourceNotes:      draft.GetSourceNotes(),
		AssistantTraceId: traceID,
	}, nil
}

// ── FinalizeFactorDraft ──

func (s *FactorAIService) FinalizeFactorDraft(ctx context.Context, userID uuid.UUID, req *proto.FinalizeFactorDraftRequest) (*proto.FinalizeFactorDraftResponse, error) {
	provider, err := s.ResolveProvider(ctx, userID)
	if err != nil {
		return nil, errors.New("AI service not available")
	}

	convID, err := s.EnsureConversation(ctx, userID, req.GetConversationId())
	if err != nil {
		return nil, err
	}
	turnID := "turn_" + uuid.New().String()[:8]

	userPrompt := "请根据对话历史生成最终因子草稿，确保所有字段完整。"
	if conv, cerr := s.convRepo.GetByID(ctx, convID); cerr == nil && len(conv.WorkingDraft) > 2 {
		userPrompt = fmt.Sprintf("当前工作草稿：%s\n\n请生成最终因子草稿。", string(conv.WorkingDraft))
	}

	messages := []ai.Message{
		{Role: "system", Content: BuildFactorAssistSystemPrompt("zh-CN")},
		{Role: "user", Content: userPrompt},
	}

	responseContent, err := factorChatStreamCollect(ctx, provider, messages)
	if err != nil {
		return nil, fmt.Errorf("AI call failed: %w", err)
	}

	draft, questions, warnings := ParseFactorAssistResponse(responseContent)

	traceID := "trace_" + uuid.New().String()[:8]
	trace := &repo.FactorAITrace{
		TraceID:         traceID,
		OwnerID:         userID.String(),
		RequestType:     "FinalizeFactorDraft",
		UserInput:       safeUTF8(userPrompt),
		ContextSummary:  fmt.Sprintf("conv=%s", convID),
		ModelName:       provider.GetModelName(),
		ModelProvider:   provider.GetProviderName(),
		PromptVersion:   "1.0",
		ResponseSummary: safeUTF8(truncateStr(responseContent, 500)),
		SourceNotes:     safeUTF8(draft.GetSourceNotes()),
		Warnings:        pq.StringArray(draft.GetWarnings()),
		ConversationID:  convID,
		TurnID:          turnID,
	}
	if err := s.traceRepo.Create(ctx, trace); err != nil {
		return nil, fmt.Errorf("create AI trace: %w", err)
	}

	UpdateConvDraft(ctx, s.convRepo, convID, draft, questions, warnings)
	_ = s.convRepo.UpdateStatus(ctx, convID, "finalized")

	return &proto.FinalizeFactorDraftResponse{
		ConversationId:   convID,
		TurnId:           turnID,
		Draft:            draft,
		AssistantTraceId: traceID,
	}, nil
}

// ── Prompt builders ──

func BuildFactorAssistSystemPrompt(lang string) string {
	return `你是一个量化因子设计助手。用户用自然语言描述研究想法，你将其转化为结构化的因子定义。

你必须输出 JSON，格式如下：
{
  "display_name": "因子名称（简短中文）",
  "factor_id_suggestion": "英文ID（如 mom_20）",
  "kind": "TIME_SERIES 或 CROSS_SECTION",
  "category": "momentum|volatility|technical|value|cross_sectional|fundamental|sentiment|macro|other",
  "formula": "DSL公式",
  "horizon": "周期（如 20BARS）",
  "params_json": "参数JSON",
  "rationale": "经济含义解释（≥30字）",
  "requires_kind": "SINGLE|PANEL|UNIVERSE",
  "warnings": ["风险提示"],
  "source_notes": "生成说明",
  "questions": ["需要用户补充的问题"],
  "neutralization": [],
  "winsorize": [],
  "standardize": "none"
}

可用字段：open（开盘价）、high（最高价）、low（最低价）、close（收盘价）、volume（成交量）
可用函数：return(field, window)、sma(field, window)、std(field, window)、rank(field)、zscore(field)、rsi(window)、atr(window)、lag(field, window)、delta(field, window)

JSON 外不要输出任何其他内容。`
}

func buildFactorAssistUserPrompt(req *proto.AssistFactorRequest) string {
	prompt := fmt.Sprintf("用户研究想法：%s", req.GetUserIdea())
	if req.GetHypothesisId() != "" {
		prompt += fmt.Sprintf("\n关联假设ID：%s", req.GetHypothesisId())
	}
	if req.GetDatasetId() != "" {
		prompt += fmt.Sprintf("\n关联数据集ID：%s", req.GetDatasetId())
	}
	return prompt
}

func buildFactorContinuationSystemPrompt(lang string) string {
	return `你是一个量化因子设计助手。用户正在修改现有因子草稿。

根据用户的反馈更新因子定义。输出 JSON，格式与初始生成相同。

JSON 外不要输出任何其他内容。`
}

// ── Response parser ──

func ParseFactorAssistResponse(content string) (*proto.FactorDraft, []string, []string) {
	// Extract JSON from AI response
	jsonStr := extractJSONFromResponse(content)
	if jsonStr == "" {
		return &proto.FactorDraft{
			DisplayName: "AI生成因子",
			Kind:        proto.FactorKind_FACTOR_KIND_TIME_SERIES,
			Category:    "other",
			Formula:     "return(close, 20)",
			Horizon:     "20BARS",
			SourceNotes: content,
		}, nil, nil
	}

	var parsed struct {
		DisplayName        string    `json:"display_name"`
		FactorIDSuggestion string    `json:"factor_id_suggestion"`
		Kind               string    `json:"kind"`
		Category           string    `json:"category"`
		Formula            string    `json:"formula"`
		Horizon            string    `json:"horizon"`
		ParamsJSON         string    `json:"params_json"`
		Rationale          string    `json:"rationale"`
		RequiresKind       string    `json:"requires_kind"`
		Neutralization     []string  `json:"neutralization"`
		Winsorize          []float64 `json:"winsorize"`
		Standardize        string    `json:"standardize"`
		Warnings           []string  `json:"warnings"`
		SourceNotes        string    `json:"source_notes"`
		Questions          []string  `json:"questions"`
	}
	if err := json.Unmarshal([]byte(jsonStr), &parsed); err != nil {
		return &proto.FactorDraft{
			DisplayName: "解析失败",
			Kind:        proto.FactorKind_FACTOR_KIND_TIME_SERIES,
			Category:    "other",
			SourceNotes: content,
		}, nil, nil
	}

	kind := proto.FactorKind_FACTOR_KIND_TIME_SERIES
	if parsed.Kind == "CROSS_SECTION" {
		kind = proto.FactorKind_FACTOR_KIND_CROSS_SECTION
	}

	return &proto.FactorDraft{
		DisplayName:        parsed.DisplayName,
		FactorIdSuggestion: parsed.FactorIDSuggestion,
		Kind:               kind,
		Category:           parsed.Category,
		Formula:            parsed.Formula,
		Horizon:            parsed.Horizon,
		ParamsJson:         parsed.ParamsJSON,
		Rationale:          parsed.Rationale,
		RequiresKind:       parsed.RequiresKind,
		Neutralization:     parsed.Neutralization,
		Winsorize:          parsed.Winsorize,
		Standardize:        parsed.Standardize,
		Warnings:           parsed.Warnings,
		SourceNotes:        parsed.SourceNotes,
	}, parsed.Questions, parsed.Warnings
}

func extractJSONFromResponse(content string) string {
	start := strings.Index(content, "{")
	end := strings.LastIndex(content, "}")
	if start >= 0 && end > start {
		return safeUTF8(content[start : end+1])
	}
	return ""
}

func UpdateConvDraft(ctx context.Context, convRepo *repo.FactorAIConversationRepository, convID string, draft *proto.FactorDraft, questions, warnings []string) {
	draftJSON, _ := json.Marshal(map[string]interface{}{
		"display_name":         draft.GetDisplayName(),
		"factor_id_suggestion": draft.GetFactorIdSuggestion(),
		"kind":                 draft.GetKind().String(),
		"category":             draft.GetCategory(),
		"formula":              draft.GetFormula(),
		"horizon":              draft.GetHorizon(),
		"params_json":          draft.GetParamsJson(),
		"rationale":            draft.GetRationale(),
		"requires_kind":        draft.GetRequiresKind(),
		"warnings":             draft.GetWarnings(),
		"source_notes":         draft.GetSourceNotes(),
	})
	_ = convRepo.UpdateWorkingDraft(ctx, convID, draftJSON, []string{}, questions, warnings, draft.GetSourceNotes())
}

// truncateStr truncates s to at most n runes, preserving valid UTF-8.
func truncateStr(s string, n int) string {
	runes := []rune(s)
	if len(runes) <= n {
		return s
	}
	return string(runes[:n]) + "..."
}

// safeUTF8 filters out any invalid UTF-8 byte sequences from s.
func safeUTF8(s string) string {
	// Go strings are always valid UTF-8, but after JSON extraction from AI
	// responses, multi-byte characters may be split. Use strings.ToValidUTF8.
	return strings.ToValidUTF8(s, "")
}

// ── Exported helpers for SSE / external callers ──

// SaveTrace creates a factor AI trace record. Exported for SSE handler.
func (s *FactorAIService) SaveTrace(ctx context.Context, userID uuid.UUID, convID, turnID, traceID, requestType, userInput, responseContent, modelName, modelProvider string, draft *proto.FactorDraft, warnings []string) error {
	t := &repo.FactorAITrace{
		TraceID:         traceID,
		OwnerID:         userID.String(),
		RequestType:     requestType,
		UserInput:       safeUTF8(userInput),
		ContextSummary:  fmt.Sprintf("conv=%s", convID),
		ModelName:       modelName,
		ModelProvider:   modelProvider,
		PromptVersion:   "1.0",
		ResponseSummary: safeUTF8(truncateStr(responseContent, 500)),
		SourceNotes:     safeUTF8(draft.GetSourceNotes()),
		Warnings:        pq.StringArray(warnings),
		ConversationID:  convID,
		TurnID:          turnID,
	}
	return s.traceRepo.Create(ctx, t)
}

// UpdateConversationDraft persists the working draft for an AI conversation.
func (s *FactorAIService) UpdateConversationDraft(ctx context.Context, convID string, draft *proto.FactorDraft, questions, warnings []string) {
	UpdateConvDraft(ctx, s.convRepo, convID, draft, questions, warnings)
}

func (s *FactorAIService) WorkingDraftJSON(ctx context.Context, convID string) string {
	conv, err := s.convRepo.GetByID(ctx, convID)
	if err != nil || len(conv.WorkingDraft) <= 2 {
		return ""
	}
	return string(conv.WorkingDraft)
}
