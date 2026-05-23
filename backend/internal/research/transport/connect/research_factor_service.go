package connect

import (
	"context"

	"connectrpc.com/connect"

	proto "anttrader/gen/proto"
	researchsvc "anttrader/internal/research/service"
)

type researchFactorHandler struct {
	svc    researchsvc.FactorRegistry
	aiSvc  *researchsvc.FactorAIService
}

func (h *researchFactorHandler) CreateFactor(
	ctx context.Context, req *connect.Request[proto.CreateFactorRequest],
) (*connect.Response[proto.CreateFactorResponse], error) {
	userID := mustUserID(ctx)
	f, err := h.svc.CreateFactor(ctx, userID, req.Msg)
	if err != nil {
		return nil, err
	}
	return connect.NewResponse(&proto.CreateFactorResponse{Factor: f}), nil
}

func (h *researchFactorHandler) ListFactors(
	ctx context.Context, req *connect.Request[proto.ListFactorsRequest],
) (*connect.Response[proto.ListFactorsResponse], error) {
	kind := proto.FactorKind_FACTOR_KIND_UNSPECIFIED
	if req.Msg.Kind != nil {
		kind = *req.Msg.Kind
	}
	status := proto.FactorStatus_FACTOR_STATUS_UNSPECIFIED
	if req.Msg.Status != nil {
		status = *req.Msg.Status
	}
	source := ""
	if req.Msg.Source != nil {
		source = factorSourceToString(*req.Msg.Source)
	}
	category := ""
	if req.Msg.Category != nil {
		category = *req.Msg.Category
	}
	factors, err := h.svc.ListFactors(ctx, kind, status, source, category, int(req.Msg.Limit), int(req.Msg.Offset))
	if err != nil {
		return nil, err
	}
	return connect.NewResponse(&proto.ListFactorsResponse{Factors: factors}), nil
}

func (h *researchFactorHandler) GetFactor(
	ctx context.Context, req *connect.Request[proto.GetFactorRequest],
) (*connect.Response[proto.GetFactorResponse], error) {
	f, err := h.svc.GetFactor(ctx, req.Msg.FactorId)
	if err != nil {
		return nil, err
	}
	return connect.NewResponse(&proto.GetFactorResponse{Factor: f}), nil
}

func (h *researchFactorHandler) RunSingleFactorTest(
	ctx context.Context, req *connect.Request[proto.RunSingleFactorTestRequest],
) (*connect.Response[proto.RunSingleFactorTestResponse], error) {
	userID := mustUserID(ctx)
	taskID, err := h.svc.RunSingleFactorTest(ctx, userID, req.Msg)
	if err != nil {
		return nil, err
	}
	return connect.NewResponse(&proto.RunSingleFactorTestResponse{TaskId: taskID}), nil
}

func (h *researchFactorHandler) StreamFactorTestEvents(
	ctx context.Context, req *connect.Request[proto.StreamFactorTestEventsRequest],
	stream *connect.ServerStream[proto.FactorTestEvent],
) error {
	return connect.NewError(connect.CodeUnimplemented, nil)
}

func (h *researchFactorHandler) ApproveFactor(
	ctx context.Context, req *connect.Request[proto.ApproveFactorRequest],
) (*connect.Response[proto.ApproveFactorResponse], error) {
	if err := h.svc.ApproveFactor(ctx, req.Msg.FactorId); err != nil {
		return nil, err
	}
	f, _ := h.svc.GetFactor(ctx, req.Msg.FactorId)
	return connect.NewResponse(&proto.ApproveFactorResponse{Factor: f}), nil
}

func (h *researchFactorHandler) DeprecateFactor(
	ctx context.Context, req *connect.Request[proto.DeprecateFactorRequest],
) (*connect.Response[proto.DeprecateFactorResponse], error) {
	if err := h.svc.DeprecateFactor(ctx, req.Msg.FactorId); err != nil {
		return nil, err
	}
	f, _ := h.svc.GetFactor(ctx, req.Msg.FactorId)
	return connect.NewResponse(&proto.DeprecateFactorResponse{Factor: f}), nil
}

// ── New RPC handlers ──

func (h *researchFactorHandler) ValidateFactorFormula(
	ctx context.Context, req *connect.Request[proto.ValidateFactorFormulaRequest],
) (*connect.Response[proto.ValidateFactorFormulaResponse], error) {
	res, err := h.svc.ValidateFormula(ctx, req.Msg)
	if err != nil {
		return nil, err
	}
	return connect.NewResponse(res), nil
}

func (h *researchFactorHandler) AssistFactor(
	ctx context.Context, req *connect.Request[proto.AssistFactorRequest],
) (*connect.Response[proto.AssistFactorResponse], error) {
	userID := mustUserID(ctx)
	if h.aiSvc == nil {
		return nil, connect.NewError(connect.CodeUnavailable, nil)
	}
	res, err := h.aiSvc.AssistFactor(ctx, userID, req.Msg)
	if err != nil {
		return nil, err
	}
	return connect.NewResponse(res), nil
}

func (h *researchFactorHandler) ContinueFactorConversation(
	ctx context.Context, req *connect.Request[proto.ContinueFactorConversationRequest],
) (*connect.Response[proto.ContinueFactorConversationResponse], error) {
	userID := mustUserID(ctx)
	if h.aiSvc == nil {
		return nil, connect.NewError(connect.CodeUnavailable, nil)
	}
	res, err := h.aiSvc.ContinueFactorConversation(ctx, userID, req.Msg)
	if err != nil {
		return nil, err
	}
	return connect.NewResponse(res), nil
}

func (h *researchFactorHandler) FinalizeFactorDraft(
	ctx context.Context, req *connect.Request[proto.FinalizeFactorDraftRequest],
) (*connect.Response[proto.FinalizeFactorDraftResponse], error) {
	userID := mustUserID(ctx)
	if h.aiSvc == nil {
		return nil, connect.NewError(connect.CodeUnavailable, nil)
	}
	res, err := h.aiSvc.FinalizeFactorDraft(ctx, userID, req.Msg)
	if err != nil {
		return nil, err
	}
	return connect.NewResponse(res), nil
}

func (h *researchFactorHandler) ExplainFactorFormula(
	ctx context.Context, req *connect.Request[proto.ExplainFactorFormulaRequest],
) (*connect.Response[proto.ExplainFactorFormulaResponse], error) {
	res, err := h.svc.ExplainFormula(ctx, req.Msg)
	if err != nil {
		return nil, err
	}
	return connect.NewResponse(res), nil
}

func (h *researchFactorHandler) ListFormulaTemplates(
	ctx context.Context, req *connect.Request[proto.ListFormulaTemplatesRequest],
) (*connect.Response[proto.ListFormulaTemplatesResponse], error) {
	templates := researchsvc.ListFactorTemplates()
	return connect.NewResponse(&proto.ListFormulaTemplatesResponse{Templates: templates}), nil
}

// ── Helpers ──

func factorSourceToString(s proto.FactorSource) string {
	switch s {
	case proto.FactorSource_FACTOR_SOURCE_MANUAL:
		return "manual"
	case proto.FactorSource_FACTOR_SOURCE_TEMPLATE:
		return "template"
	case proto.FactorSource_FACTOR_SOURCE_AI_GENERATED:
		return "ai_generated"
	case proto.FactorSource_FACTOR_SOURCE_AI_MODIFIED:
		return "ai_modified"
	default:
		return ""
	}
}

// ResearchFactorHandler exports the handler for server wiring.
type ResearchFactorHandler = researchFactorHandler

// NewResearchFactorHandler creates a handler without AI service.
func NewResearchFactorHandler(svc researchsvc.FactorRegistry) *researchFactorHandler {
	return &researchFactorHandler{svc: svc}
}

// NewResearchFactorHandlerWithAI creates a handler with AI service.
func NewResearchFactorHandlerWithAI(svc researchsvc.FactorRegistry, aiSvc *researchsvc.FactorAIService) *researchFactorHandler {
	return &researchFactorHandler{svc: svc, aiSvc: aiSvc}
}
