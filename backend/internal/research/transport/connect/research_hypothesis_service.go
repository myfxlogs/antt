package connect

import (
	"context"

	"connectrpc.com/connect"

	proto "anttrader/gen/proto"
	researchsvc "anttrader/internal/research/service"
)

type researchHypothesisHandler struct {
	svc researchsvc.HypothesisService
}

func (h *researchHypothesisHandler) CreateHypothesis(
	ctx context.Context, req *connect.Request[proto.CreateHypothesisRequest],
) (*connect.Response[proto.CreateHypothesisResponse], error) {
	userID := mustUserID(ctx)
	hyp, err := h.svc.Create(ctx, userID, req.Msg)
	if err != nil {
		return nil, err
	}
	return connect.NewResponse(&proto.CreateHypothesisResponse{Hypothesis: hyp}), nil
}

func (h *researchHypothesisHandler) GetHypothesis(
	ctx context.Context, req *connect.Request[proto.GetHypothesisRequest],
) (*connect.Response[proto.GetHypothesisResponse], error) {
	userID := mustUserID(ctx)
	hyp, err := h.svc.Get(ctx, userID, req.Msg.HypothesisId)
	if err != nil {
		return nil, err
	}
	return connect.NewResponse(&proto.GetHypothesisResponse{Hypothesis: hyp}), nil
}

func (h *researchHypothesisHandler) ListHypotheses(
	ctx context.Context, req *connect.Request[proto.ListHypothesesRequest],
) (*connect.Response[proto.ListHypothesesResponse], error) {
	userID := mustUserID(ctx)
	hyps, err := h.svc.List(ctx, userID, int(req.Msg.Limit), int(req.Msg.Offset))
	if err != nil {
		return nil, err
	}
	return connect.NewResponse(&proto.ListHypothesesResponse{Hypotheses: hyps}), nil
}

func (h *researchHypothesisHandler) ArchiveHypothesis(
	ctx context.Context, req *connect.Request[proto.ArchiveHypothesisRequest],
) (*connect.Response[proto.ArchiveHypothesisResponse], error) {
	userID := mustUserID(ctx)
	hyp, err := h.svc.Archive(ctx, userID, req.Msg.HypothesisId)
	if err != nil {
		return nil, err
	}
	return connect.NewResponse(&proto.ArchiveHypothesisResponse{Hypothesis: hyp}), nil
}

// ── AI assistance (doc §11) ──

func (h *researchHypothesisHandler) AssistHypothesis(
	ctx context.Context, req *connect.Request[proto.AssistHypothesisRequest],
) (*connect.Response[proto.AssistHypothesisResponse], error) {
	userID := mustUserID(ctx)
	resp, err := h.svc.AssistHypothesis(ctx, userID, req.Msg)
	if err != nil {
		return nil, err
	}
	return connect.NewResponse(resp), nil
}

func (h *researchHypothesisHandler) ContinueHypothesisConversation(
	ctx context.Context, req *connect.Request[proto.ContinueHypothesisConversationRequest],
) (*connect.Response[proto.ContinueHypothesisConversationResponse], error) {
	userID := mustUserID(ctx)
	resp, err := h.svc.ContinueHypothesisConversation(ctx, userID, req.Msg)
	if err != nil {
		return nil, err
	}
	return connect.NewResponse(resp), nil
}

func (h *researchHypothesisHandler) FinalizeHypothesisDraft(
	ctx context.Context, req *connect.Request[proto.FinalizeHypothesisDraftRequest],
) (*connect.Response[proto.FinalizeHypothesisDraftResponse], error) {
	userID := mustUserID(ctx)
	resp, err := h.svc.FinalizeHypothesisDraft(ctx, userID, req.Msg)
	if err != nil {
		return nil, err
	}
	return connect.NewResponse(resp), nil
}

func (h *researchHypothesisHandler) RefineEconomicRationale(
	ctx context.Context, req *connect.Request[proto.RefineEconomicRationaleRequest],
) (*connect.Response[proto.RefineEconomicRationaleResponse], error) {
	userID := mustUserID(ctx)
	resp, err := h.svc.RefineEconomicRationale(ctx, userID, req.Msg)
	if err != nil {
		return nil, err
	}
	return connect.NewResponse(resp), nil
}

func (h *researchHypothesisHandler) ExplainHorizon(
	ctx context.Context, req *connect.Request[proto.ExplainHorizonRequest],
) (*connect.Response[proto.ExplainHorizonResponse], error) {
	userID := mustUserID(ctx)
	resp, err := h.svc.ExplainHorizon(ctx, userID, req.Msg)
	if err != nil {
		return nil, err
	}
	return connect.NewResponse(resp), nil
}

func (h *researchHypothesisHandler) ExplainDirection(
	ctx context.Context, req *connect.Request[proto.ExplainDirectionRequest],
) (*connect.Response[proto.ExplainDirectionResponse], error) {
	userID := mustUserID(ctx)
	resp, err := h.svc.ExplainDirection(ctx, userID, req.Msg)
	if err != nil {
		return nil, err
	}
	return connect.NewResponse(resp), nil
}

// ResearchHypothesisHandler exports the handler for server wiring.
type ResearchHypothesisHandler = researchHypothesisHandler

// NewResearchHypothesisHandler creates a handler for server wiring.
func NewResearchHypothesisHandler(svc researchsvc.HypothesisService) *researchHypothesisHandler {
	return &researchHypothesisHandler{svc: svc}
}
