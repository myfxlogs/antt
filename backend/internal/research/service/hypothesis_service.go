package research

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/lib/pq"
	"google.golang.org/protobuf/types/known/timestamppb"

	proto "anttrader/gen/proto"
	"anttrader/internal/ai"
	repo "anttrader/internal/research/repository"
	"anttrader/internal/service"
)

// ── Horizon & Direction presets (doc §9, §10) ──

var validHorizonPresets = map[string]bool{
	"intraday": true, "short_term": true, "swing": true,
	"medium_term": true, "long_term": true, "custom": true,
}

var validDirectionPresets = map[string]bool{
	"bullish": true, "bearish": true, "mean_reversion": true,
	"trend_following": true, "relationship_only": true,
}

var horizonPresetToDefault = map[string]string{
	"intraday":    "intraday:4H",
	"short_term":  "short_term:3D",
	"swing":       "swing:20D",
	"medium_term": "medium_term:60D",
	"long_term":   "long_term:120D",
}

// mapLegacyDirection maps legacy long/short to canonical direction_preset values.
func mapLegacyDirection(v string) string {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case "long":
		return "bullish"
	case "short":
		return "bearish"
	default:
		return v
	}
}

// ── Interface ──

// HypothesisService manages research hypotheses.
type HypothesisService interface {
	Create(ctx context.Context, userID uuid.UUID, req *proto.CreateHypothesisRequest) (*proto.ResearchHypothesis, error)
	Get(ctx context.Context, userID uuid.UUID, hypothesisID string) (*proto.ResearchHypothesis, error)
	List(ctx context.Context, userID uuid.UUID, limit, offset int) ([]*proto.ResearchHypothesis, error)
	Archive(ctx context.Context, userID uuid.UUID, hypothesisID string) (*proto.ResearchHypothesis, error)

	// AI assistance (doc §11)
	AssistHypothesis(ctx context.Context, userID uuid.UUID, req *proto.AssistHypothesisRequest) (*proto.AssistHypothesisResponse, error)
	ContinueHypothesisConversation(ctx context.Context, userID uuid.UUID, req *proto.ContinueHypothesisConversationRequest) (*proto.ContinueHypothesisConversationResponse, error)
	FinalizeHypothesisDraft(ctx context.Context, userID uuid.UUID, req *proto.FinalizeHypothesisDraftRequest) (*proto.FinalizeHypothesisDraftResponse, error)
	RefineEconomicRationale(ctx context.Context, userID uuid.UUID, req *proto.RefineEconomicRationaleRequest) (*proto.RefineEconomicRationaleResponse, error)
	ExplainHorizon(ctx context.Context, userID uuid.UUID, req *proto.ExplainHorizonRequest) (*proto.ExplainHorizonResponse, error)
	ExplainDirection(ctx context.Context, userID uuid.UUID, req *proto.ExplainDirectionRequest) (*proto.ExplainDirectionResponse, error)
}

// ── Implementation ──

type hypothesisService struct {
	repo      *repo.ResearchHypothesisRepository
	traceRepo *repo.ResearchHypothesisAITraceRepository
	convRepo  *repo.ResearchHypothesisAIConversationRepository
	aiManager *ai.Manager
	aiCfgSvc  *service.AIConfigService
}

// NewHypothesisService constructs a HypothesisService.
func NewHypothesisService(repo *repo.ResearchHypothesisRepository, traceRepo *repo.ResearchHypothesisAITraceRepository, convRepo *repo.ResearchHypothesisAIConversationRepository, aiManager *ai.Manager, aiCfgSvc *service.AIConfigService) HypothesisService {
	return &hypothesisService{repo: repo, traceRepo: traceRepo, convRepo: convRepo, aiManager: aiManager, aiCfgSvc: aiCfgSvc}
}

// ensureConversation returns or creates a conversation for the given ID and user.
func (s *hypothesisService) ensureConversation(ctx context.Context, userID uuid.UUID, conversationID string) (string, error) {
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
	// Create new conversation
	conv := &repo.ResearchHypothesisAIConversation{
		ConversationID:    "conv_" + uuid.New().String()[:8],
		OwnerID:           userID,
		Status:            "active",
		WorkingDraft:      json.RawMessage("{}"),
		LastMissingFields: pq.StringArray{},
		LastWarnings:      pq.StringArray{},
		LastSourceNotes:   "",
	}
	if err := s.convRepo.Create(ctx, conv); err != nil {
		return "", fmt.Errorf("create conversation: %w", err)
	}
	return conv.ConversationID, nil
}

// chatStreamCollect calls provider.StreamChat, collects all chunks into a single string,
// and returns an ai.Response-compatible result. Uses the streaming path to avoid gateway
// timeouts on long AI responses (doc §13 — 数据流优先原则).
func chatStreamCollect(ctx context.Context, provider ai.AIProvider, messages []ai.Message) (string, error) {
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

// resolveProvider returns the AI provider for the given user, using the same
// resolution order as the main AI chat path (cfg by role → cfg by user → global fallback).
func (s *hypothesisService) resolveProvider(ctx context.Context, userID uuid.UUID) (ai.AIProvider, error) {
	// 1. Try the user's configured primary provider via AIConfigService.
	if s.aiCfgSvc != nil {
		if p, err := s.aiCfgSvc.GetProviderByRole(ctx, userID, "default"); err == nil && p != nil {
			return p, nil
		}
	}
	// 2. Fallback: global current provider from ai.Manager.
	if s.aiManager != nil {
		if p, err := s.aiManager.GetCurrentProvider(); err == nil && p != nil {
			return p, nil
		}
	}
	return nil, errors.New("no current provider set")
}

// ── Create ──

func (s *hypothesisService) Create(ctx context.Context, userID uuid.UUID, req *proto.CreateHypothesisRequest) (*proto.ResearchHypothesis, error) {
	if req.GetTitle() == "" {
		return nil, errors.New("title is required")
	}
	if len(req.GetEconomicRationale()) < 30 {
		return nil, errors.New("economic_rationale must be at least 30 characters")
	}

	// Validate horizon
	horizonPreset := req.GetHorizonPreset()
	targetHorizon := req.GetTargetHorizon()
	if horizonPreset != "" {
		if !validHorizonPresets[horizonPreset] {
			return nil, fmt.Errorf("invalid horizon_preset: %s", horizonPreset)
		}
		// If preset provided but no target_horizon, use default
		if targetHorizon == "" {
			if def, ok := horizonPresetToDefault[horizonPreset]; ok {
				targetHorizon = def
			}
		}
	} else if targetHorizon != "" {
		// Legacy: auto-detect preset from target_horizon
		horizonPreset = detectHorizonPreset(targetHorizon)
	}
	if targetHorizon == "" {
		return nil, errors.New("target_horizon is required")
	}

	// Validate direction
	directionPreset := req.GetDirectionPreset()
	expectedDirection := req.GetExpectedDirection()
	if directionPreset != "" {
		if !validDirectionPresets[directionPreset] {
			return nil, fmt.Errorf("invalid direction_preset: %s", directionPreset)
		}
		expectedDirection = directionPreset
	} else if expectedDirection != "" {
		expectedDirection = mapLegacyDirection(expectedDirection)
		directionPreset = expectedDirection
		if !validDirectionPresets[directionPreset] {
			directionPreset = "custom"
		}
	}

	// Validate assistant_trace_id ownership
	assistantTraceID := req.GetAssistantTraceId()
	if assistantTraceID != "" {
		trace, err := s.traceRepo.GetByID(ctx, assistantTraceID)
		if err != nil {
			return nil, fmt.Errorf("assistant_trace_id not found: %w", err)
		}
		if trace.OwnerID != userID {
			return nil, errors.New("assistant_trace_id does not belong to current user")
		}
	}

	targetUniverse, _ := json.Marshal(rawJSON(req.GetTargetUniverseJson()))
	successCriteria, _ := json.Marshal(rawJSON(req.GetSuccessCriteriaJson()))

	isAIAssisted := assistantTraceID != ""
	hypothesisID := "hyp_" + uuid.New().String()[:8]
	schemaVersion := "1.0"

	repoH := &repo.ResearchHypothesis{
		HypothesisID:      hypothesisID,
		Title:             req.GetTitle(),
		Description:       req.GetDescription(),
		EconomicRationale: req.GetEconomicRationale(),
		TargetUniverse:    targetUniverse,
		TargetHorizon:     targetHorizon,
		ExpectedDirection: expectedDirection,
		SuccessCriteria:   successCriteria,
		OwnerID:           userID,
		AIAssisted:        isAIAssisted,
		AssistantTraceID:  assistantTraceID,
		HorizonPreset:     horizonPreset,
		DirectionPreset:   directionPreset,
		SchemaVersion:     schemaVersion,
	}

	if err := s.repo.Create(ctx, repoH); err != nil {
		return nil, fmt.Errorf("create hypothesis: %w", err)
	}

	// If AI-assisted, link the trace to the hypothesis
	if isAIAssisted {
		_ = s.traceRepo.UpdateHypothesisID(ctx, assistantTraceID, hypothesisID)
		// Record accepted fields in trace
		if len(req.GetAcceptedFields()) > 0 {
			_ = s.traceRepo.UpdateAcceptedFields(ctx, assistantTraceID, req.GetAcceptedFields())
		}
	}

	return repoHypothesisToProto(repoH), nil
}

// ── Get ──

func (s *hypothesisService) Get(ctx context.Context, userID uuid.UUID, hypothesisID string) (*proto.ResearchHypothesis, error) {
	h, err := s.repo.GetByID(ctx, hypothesisID)
	if err != nil {
		return nil, fmt.Errorf("hypothesis not found: %w", err)
	}
	if h.OwnerID != userID {
		return nil, errors.New("unauthorized")
	}
	return repoHypothesisToProto(h), nil
}

// ── List ──

func (s *hypothesisService) List(ctx context.Context, userID uuid.UUID, limit, offset int) ([]*proto.ResearchHypothesis, error) {
	hypotheses, err := s.repo.List(ctx, userID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("list hypotheses: %w", err)
	}
	out := make([]*proto.ResearchHypothesis, 0, len(hypotheses))
	for _, h := range hypotheses {
		out = append(out, repoHypothesisToProto(h))
	}
	return out, nil
}

// ── Archive ──

func (s *hypothesisService) Archive(ctx context.Context, userID uuid.UUID, hypothesisID string) (*proto.ResearchHypothesis, error) {
	h, err := s.repo.GetByID(ctx, hypothesisID)
	if err != nil {
		return nil, fmt.Errorf("hypothesis not found: %w", err)
	}
	if h.OwnerID != userID {
		return nil, errors.New("unauthorized")
	}
	if err := s.repo.Archive(ctx, hypothesisID, userID); err != nil {
		return nil, fmt.Errorf("archive hypothesis: %w", err)
	}
	h, _ = s.repo.GetByID(ctx, hypothesisID)
	return repoHypothesisToProto(h), nil
}

// ── AI: AssistHypothesis (doc §11.1) ──

func (s *hypothesisService) AssistHypothesis(ctx context.Context, userID uuid.UUID, req *proto.AssistHypothesisRequest) (*proto.AssistHypothesisResponse, error) {
	provider, err := s.resolveProvider(ctx, userID)
	if err != nil {
		return nil, errors.New("AI service not available")
	}
	userIdea := req.GetUserIdea()
	if strings.TrimSpace(userIdea) == "" {
		return nil, errors.New("user_idea is required")
	}

	lang := req.GetLanguage()
	if lang == "" {
		lang = "zh-CN"
	}

	// Ensure conversation exists (create or resume)
	convID, err := s.ensureConversation(ctx, userID, req.GetConversationId())
	if err != nil {
		return nil, err
	}
	turnID := "turn_" + uuid.New().String()[:8]

	// If resuming, carry forward working_draft context
	userPrompt := buildAssistHypothesisUserPrompt(req)
	if req.GetConversationId() != "" {
		if conv, cerr := s.convRepo.GetByID(ctx, convID); cerr == nil && len(conv.WorkingDraft) > 2 {
			userPrompt += fmt.Sprintf("\n\n当前工作草稿：%s", string(conv.WorkingDraft))
		}
	}

	systemPrompt := buildAssistHypothesisSystemPrompt(lang)
	messages := []ai.Message{
		{Role: "system", Content: systemPrompt},
		{Role: "user", Content: userPrompt},
	}

	responseContent, err := chatStreamCollect(ctx, provider, messages)
	if err != nil {
		return nil, fmt.Errorf("AI call failed: %w", err)
	}

	draft, err := parseAssistHypothesisResponse(responseContent)
	if err != nil {
		return nil, fmt.Errorf("AI response parse failed: %w", err)
	}

	traceID := "trace_" + uuid.New().String()[:8]

	// Record AI trace with conversation tracking
	trace := &repo.ResearchHypothesisAITrace{
		TraceID:         traceID,
		OwnerID:         userID,
		RequestType:     "AssistHypothesis",
		UserInput:       userIdea,
		ContextSummary:  buildContextSummary(req),
		ModelName:       provider.GetModelName(),
		ModelProvider:   provider.GetProviderName(),
		PromptVersion:   "1.0",
		ResponseSummary: truncate(responseContent, 500),
		SourceNotes:     draft.SourceNotes,
		Warnings:        pq.StringArray(draft.Warnings),
		ConversationID:  convID,
		TurnID:          turnID,
	}
	if err := s.traceRepo.Create(ctx, trace); err != nil {
		return nil, fmt.Errorf("create AI trace: %w", err)
	}

	// Update conversation working draft
	workingDraftJSON, _ := json.Marshal(map[string]interface{}{
		"title":                 draft.Title,
		"description":           draft.Description,
		"economic_rationale":    draft.EconomicRationale,
		"horizon_preset":        draft.HorizonPreset,
		"target_horizon":        draft.TargetHorizon,
		"direction_preset":      draft.DirectionPreset,
		"expected_direction":    draft.ExpectedDirection,
		"success_criteria_json": draft.SuccessCriteriaJSON,
	})
	_ = s.convRepo.UpdateWorkingDraft(ctx, convID, workingDraftJSON, []string{}, []string(draft.Warnings), draft.SourceNotes)

	out := &proto.AssistHypothesisResponse{
		ConversationId:      convID,
		TurnId:              turnID,
		DraftId:             traceID,
		Title:               draft.Title,
		Description:         draft.Description,
		EconomicRationale:   draft.EconomicRationale,
		HorizonPreset:       draft.HorizonPreset,
		TargetHorizon:       draft.TargetHorizon,
		DirectionPreset:     draft.DirectionPreset,
		ExpectedDirection:   draft.ExpectedDirection,
		SuccessCriteriaJson: draft.SuccessCriteriaJSON,
		Questions:           draft.Questions,
		Warnings:            pq.StringArray(draft.Warnings),
		SourceNotes:         draft.SourceNotes,
		Disclaimer:          draft.Disclaimer,
		AssistantTraceId:    traceID,
	}
	return out, nil
}

// ── AI: ContinueHypothesisConversation (doc §11.2) ──

func (s *hypothesisService) ContinueHypothesisConversation(ctx context.Context, userID uuid.UUID, req *proto.ContinueHypothesisConversationRequest) (*proto.ContinueHypothesisConversationResponse, error) {
	provider, err := s.resolveProvider(ctx, userID)
	if err != nil {
		return nil, errors.New("AI service not available")
	}

	convID, err := s.ensureConversation(ctx, userID, req.GetConversationId())
	if err != nil {
		return nil, err
	}
	turnID := "turn_" + uuid.New().String()[:8]

	lang := req.GetLanguage()
	if lang == "" {
		lang = "zh-CN"
	}

	// Build messages with conversation context
	systemPrompt := buildContinuationSystemPrompt(lang)
	userPrompt := req.GetUserMessage()

	// Include working draft context
	if conv, cerr := s.convRepo.GetByID(ctx, convID); cerr == nil && len(conv.WorkingDraft) > 2 {
		userPrompt += fmt.Sprintf("\n\n当前工作草稿：%s", string(conv.WorkingDraft))
	}
	if req.GetCurrentDraftJson() != "" {
		userPrompt += fmt.Sprintf("\n\n用户侧表单状态：%s", req.GetCurrentDraftJson())
	}

	messages := []ai.Message{
		{Role: "system", Content: systemPrompt},
		{Role: "user", Content: userPrompt},
	}

	responseContent, err := chatStreamCollect(ctx, provider, messages)
	if err != nil {
		return nil, fmt.Errorf("AI call failed: %w", err)
	}

	draft, missing, questions := parseContinuationResponse(responseContent)

	traceID := "trace_" + uuid.New().String()[:8]
	trace := &repo.ResearchHypothesisAITrace{
		TraceID:         traceID,
		OwnerID:         userID,
		RequestType:     "ContinueHypothesisConversation",
		UserInput:       req.GetUserMessage(),
		ContextSummary:  fmt.Sprintf("conv=%s draft_fields=%d", convID, len(req.GetAcceptedFields())),
		ModelName:       provider.GetModelName(),
		ModelProvider:   provider.GetProviderName(),
		PromptVersion:   "1.0",
		ResponseSummary: truncate(responseContent, 500),
		ConversationID:  convID,
		TurnID:          turnID,
	}
	if err := s.traceRepo.Create(ctx, trace); err != nil {
		return nil, fmt.Errorf("create AI trace: %w", err)
	}

	// Update working draft if draft was returned
	if draft != "" {
		_ = s.convRepo.UpdateWorkingDraft(ctx, convID, json.RawMessage(draft), missing, []string{}, "")
	}

	// Record accepted fields if any
	if len(req.GetAcceptedFields()) > 0 {
		_ = s.traceRepo.UpdateAcceptedFields(ctx, traceID, req.GetAcceptedFields())
	}

	return &proto.ContinueHypothesisConversationResponse{
		ConversationId:   convID,
		TurnId:           turnID,
		AssistantMessage: responseContent,
		WorkingDraftJson: draft,
		MissingFields:    missing,
		Questions:        questions,
		AssistantTraceId: traceID,
	}, nil
}

// ── AI: FinalizeHypothesisDraft (doc §11.3) ──

func (s *hypothesisService) FinalizeHypothesisDraft(ctx context.Context, userID uuid.UUID, req *proto.FinalizeHypothesisDraftRequest) (*proto.FinalizeHypothesisDraftResponse, error) {
	provider, err := s.resolveProvider(ctx, userID)
	if err != nil {
		return nil, errors.New("AI service not available")
	}

	convID, err := s.ensureConversation(ctx, userID, req.GetConversationId())
	if err != nil {
		return nil, err
	}
	turnID := "turn_" + uuid.New().String()[:8]

	lang := req.GetLanguage()
	if lang == "" {
		lang = "zh-CN"
	}

	// Build finalization prompt with working draft
	userPrompt := "请根据对话历史生成最终研究假设草稿。"
	if conv, cerr := s.convRepo.GetByID(ctx, convID); cerr == nil && len(conv.WorkingDraft) > 2 {
		userPrompt = fmt.Sprintf("当前工作草稿：%s\n\n请生成最终研究假设草稿，填充所有缺失字段。", string(conv.WorkingDraft))
	}

	systemPrompt := buildAssistHypothesisSystemPrompt(lang)
	messages := []ai.Message{
		{Role: "system", Content: systemPrompt},
		{Role: "user", Content: userPrompt},
	}

	responseContent, err := chatStreamCollect(ctx, provider, messages)
	if err != nil {
		return nil, fmt.Errorf("AI call failed: %w", err)
	}

	draft, err := parseAssistHypothesisResponse(responseContent)
	if err != nil {
		return nil, fmt.Errorf("AI response parse failed: %w", err)
	}

	traceID := "trace_" + uuid.New().String()[:8]
	trace := &repo.ResearchHypothesisAITrace{
		TraceID:         traceID,
		OwnerID:         userID,
		RequestType:     "FinalizeHypothesisDraft",
		UserInput:       userPrompt,
		ContextSummary:  fmt.Sprintf("conv=%s", convID),
		ModelName:       provider.GetModelName(),
		ModelProvider:   provider.GetProviderName(),
		PromptVersion:   "1.0",
		ResponseSummary: truncate(responseContent, 500),
		SourceNotes:     draft.SourceNotes,
		Warnings:        pq.StringArray(draft.Warnings),
		ConversationID:  convID,
		TurnID:          turnID,
	}
	if err := s.traceRepo.Create(ctx, trace); err != nil {
		return nil, fmt.Errorf("create AI trace: %w", err)
	}

	// Update conversation working draft and mark as finalized
	workingDraftJSON, _ := json.Marshal(map[string]interface{}{
		"title":                 draft.Title,
		"description":           draft.Description,
		"economic_rationale":    draft.EconomicRationale,
		"horizon_preset":        draft.HorizonPreset,
		"target_horizon":        draft.TargetHorizon,
		"direction_preset":      draft.DirectionPreset,
		"expected_direction":    draft.ExpectedDirection,
		"success_criteria_json": draft.SuccessCriteriaJSON,
	})
	_ = s.convRepo.UpdateWorkingDraft(ctx, convID, workingDraftJSON, []string{}, []string(draft.Warnings), draft.SourceNotes)
	_ = s.convRepo.UpdateStatus(ctx, convID, "finalized")

	return &proto.FinalizeHypothesisDraftResponse{
		ConversationId:      convID,
		DraftId:             traceID,
		Title:               draft.Title,
		Description:         draft.Description,
		EconomicRationale:   draft.EconomicRationale,
		HorizonPreset:       draft.HorizonPreset,
		TargetHorizon:       draft.TargetHorizon,
		DirectionPreset:     draft.DirectionPreset,
		ExpectedDirection:   draft.ExpectedDirection,
		SuccessCriteriaJson: draft.SuccessCriteriaJSON,
		SourceNotes:         draft.SourceNotes,
		Warnings:            pq.StringArray(draft.Warnings),
		Disclaimer:          draft.Disclaimer,
		AssistantTraceId:    traceID,
	}, nil
}

// ── AI: RefineEconomicRationale (doc §11.4) ──

func (s *hypothesisService) RefineEconomicRationale(ctx context.Context, userID uuid.UUID, req *proto.RefineEconomicRationaleRequest) (*proto.RefineEconomicRationaleResponse, error) {
	provider, err := s.resolveProvider(ctx, userID)
	if err != nil {
		return nil, errors.New("AI service not available")
	}
	if strings.TrimSpace(req.GetTitle()) == "" && strings.TrimSpace(req.GetUserIdea()) == "" {
		return nil, errors.New("title or user_idea is required")
	}

	lang := req.GetLanguage()
	if lang == "" {
		lang = "zh-CN"
	}

	systemPrompt := buildRefineRationaleSystemPrompt(lang)
	userPrompt := buildRefineRationaleUserPrompt(req)

	messages := []ai.Message{
		{Role: "system", Content: systemPrompt},
		{Role: "user", Content: userPrompt},
	}

	responseContent, err := chatStreamCollect(ctx, provider, messages)
	if err != nil {
		return nil, fmt.Errorf("AI call failed: %w", err)
	}

	result := parseRefineRationaleResponse(responseContent)

	traceID := "trace_" + uuid.New().String()[:8]
	modelName := provider.GetModelName()
	providerName := provider.GetProviderName()

	trace := &repo.ResearchHypothesisAITrace{
		TraceID:         traceID,
		OwnerID:         userID,
		RequestType:     "RefineEconomicRationale",
		UserInput:       req.GetUserIdea(),
		ContextSummary:  fmt.Sprintf("title=%s horizon=%s direction=%s", req.GetTitle(), req.GetTargetHorizon(), req.GetExpectedDirection()),
		ModelName:       modelName,
		ModelProvider:   providerName,
		PromptVersion:   "1.0",
		ResponseSummary: truncate(result.Rationale, 500),
		SourceNotes:     result.SourceNotes,
		Warnings:        pq.StringArray(result.Warnings),
	}
	if err := s.traceRepo.Create(ctx, trace); err != nil {
		return nil, fmt.Errorf("create AI trace: %w", err)
	}

	return &proto.RefineEconomicRationaleResponse{
		EconomicRationale: result.Rationale,
		QualityWarnings:   result.Warnings,
		SourceNotes:       result.SourceNotes,
		Disclaimer:        result.Disclaimer,
		AssistantTraceId:  traceID,
	}, nil
}

// ── AI: ExplainHorizon (doc §11.3) ──

func (s *hypothesisService) ExplainHorizon(ctx context.Context, userID uuid.UUID, req *proto.ExplainHorizonRequest) (*proto.ExplainHorizonResponse, error) {
	userIdea := req.GetUserIdea()
	lang := req.GetLanguage()
	preset, targetHorizon, explanation := explainHorizonFromIdea(userIdea, lang)
	return &proto.ExplainHorizonResponse{
		RecommendedHorizonPreset: preset,
		RecommendedTargetHorizon: targetHorizon,
		Explanation:              explanation,
	}, nil
}

// ── AI: ExplainDirection (doc §11.4) ──

func (s *hypothesisService) ExplainDirection(ctx context.Context, userID uuid.UUID, req *proto.ExplainDirectionRequest) (*proto.ExplainDirectionResponse, error) {
	userIdea := req.GetUserIdea()
	lang := req.GetLanguage()
	preset, expectedDir, explanation := explainDirectionFromIdea(userIdea, lang)
	return &proto.ExplainDirectionResponse{
		RecommendedDirectionPreset:   preset,
		RecommendedExpectedDirection: expectedDir,
		Explanation:                  explanation,
	}, nil
}

// ── Helpers ──

func rawJSON(s string) json.RawMessage {
	if s == "" {
		return nil
	}
	if json.Valid([]byte(s)) {
		return json.RawMessage(s)
	}
	b, _ := json.Marshal(s)
	return b
}

// truncate truncates s to at most n runes, preserving valid UTF-8.
func truncate(s string, n int) string {
	runes := []rune(s)
	if len(runes) <= n {
		return s
	}
	return string(runes[:n]) + "..."
}

func detectHorizonPreset(targetHorizon string) string {
	th := strings.ToLower(strings.TrimSpace(targetHorizon))
	switch {
	case strings.Contains(th, "intraday") || strings.HasSuffix(th, ":4h"):
		return "intraday"
	case strings.Contains(th, "short") || strings.HasSuffix(th, ":3d"):
		return "short_term"
	case strings.Contains(th, "swing") || strings.HasSuffix(th, ":20d"):
		return "swing"
	case strings.Contains(th, "medium") || strings.HasSuffix(th, ":60d"):
		return "medium_term"
	case strings.Contains(th, "long") || strings.HasSuffix(th, ":120d"):
		return "long_term"
	default:
		return "custom"
	}
}

// ── Conversion helpers ──

func repoHypothesisToProto(h *repo.ResearchHypothesis) *proto.ResearchHypothesis {
	if h == nil {
		return nil
	}
	return &proto.ResearchHypothesis{
		HypothesisId:            h.HypothesisID,
		Title:                   h.Title,
		Description:             h.Description,
		EconomicRationale:       h.EconomicRationale,
		TargetUniverseJson:      string(h.TargetUniverse),
		TargetHorizon:           h.TargetHorizon,
		ExpectedDirection:       h.ExpectedDirection,
		SuccessCriteriaJson:     string(h.SuccessCriteria),
		OwnerId:                 h.OwnerID.String(),
		IsArchived:              h.IsArchived,
		AiAssisted:              h.AIAssisted,
		AssistantTraceId:        h.AssistantTraceID,
		HorizonPreset:           h.HorizonPreset,
		DirectionPreset:         h.DirectionPreset,
		HypothesisSchemaVersion: h.SchemaVersion,
		CreatedAt:               timeToTimestamp(h.CreatedAt),
		UpdatedAt:               timeToTimestamp(h.UpdatedAt),
	}
}

func timeToTimestamp(t time.Time) *timestamppb.Timestamp {
	if t.IsZero() {
		return nil
	}
	return timestamppb.New(t)
}
