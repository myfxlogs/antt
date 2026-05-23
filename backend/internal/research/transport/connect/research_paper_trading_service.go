package connect

import (
	"context"

	"connectrpc.com/connect"

	proto "anttrader/gen/proto"
	researchsvc "anttrader/internal/research/service"
)

type researchPaperTradingHandler struct {
	svc researchsvc.PaperTradingBridge
}

func (h *researchPaperTradingHandler) StartPaperTrading(
	ctx context.Context, req *connect.Request[proto.StartPaperTradingRequest],
) (*connect.Response[proto.StartPaperTradingResponse], error) {
	userID := mustUserID(ctx)
	runID, err := h.svc.StartPaperTrading(ctx, userID, req.Msg.SubjectKind, req.Msg.SubjectId, req.Msg.HypothesisId, req.Msg.DurationDays)
	if err != nil {
		return nil, err
	}
	return connect.NewResponse(&proto.StartPaperTradingResponse{
		Run: &proto.PaperTradingRun{Id: runID, Status: "running"},
	}), nil
}

func (h *researchPaperTradingHandler) StopPaperTrading(
	ctx context.Context, req *connect.Request[proto.StopPaperTradingRequest],
) (*connect.Response[proto.StopPaperTradingResponse], error) {
	if err := h.svc.StopPaperTrading(ctx, req.Msg.RunId); err != nil {
		return nil, err
	}
	return connect.NewResponse(&proto.StopPaperTradingResponse{}), nil
}

func (h *researchPaperTradingHandler) GetPaperTrading(
	ctx context.Context, req *connect.Request[proto.GetPaperTradingRequest],
) (*connect.Response[proto.GetPaperTradingResponse], error) {
	run, err := h.svc.GetPaperTradingStatus(ctx, req.Msg.RunId)
	if err != nil {
		return nil, err
	}
	return connect.NewResponse(&proto.GetPaperTradingResponse{
		Run: &proto.PaperTradingRun{
			Id:          run.ID,
			SubjectKind: run.SubjectKind,
			SubjectId:   run.SubjectID,
			Status:      run.Status,
			MetricsJson: string(run.Metrics),
		},
	}), nil
}

func (h *researchPaperTradingHandler) ListPaperTrading(
	ctx context.Context, req *connect.Request[proto.ListPaperTradingRequest],
) (*connect.Response[proto.ListPaperTradingResponse], error) {
	return connect.NewResponse(&proto.ListPaperTradingResponse{}), nil
}

func (h *researchPaperTradingHandler) StreamPaperTrading(
	ctx context.Context, req *connect.Request[proto.StreamPaperTradingRequest],
	stream *connect.ServerStream[proto.PaperTradingEvent],
) error {
	return connect.NewError(connect.CodeUnimplemented, nil)
}

func (h *researchPaperTradingHandler) RequestProductionApproval(
	ctx context.Context, req *connect.Request[proto.RequestProductionApprovalRequest],
) (*connect.Response[proto.RequestProductionApprovalResponse], error) {
	gate, err := h.svc.CheckProductionGate(ctx, req.Msg.SubjectKind, req.Msg.SubjectId)
	if err != nil {
		return nil, err
	}
	if !gate.Passed {
		return nil, connect.NewError(connect.CodeFailedPrecondition, nil)
	}
	return connect.NewResponse(&proto.RequestProductionApprovalResponse{}), nil
}

func (h *researchPaperTradingHandler) ApproveProduction(
	ctx context.Context, req *connect.Request[proto.ApproveProductionRequest],
) (*connect.Response[proto.ApproveProductionResponse], error) {
	gate, err := h.svc.CheckProductionGate(ctx, req.Msg.SubjectKind, req.Msg.SubjectId)
	if err != nil {
		return nil, err
	}
	if !gate.Passed {
		return nil, connect.NewError(connect.CodeFailedPrecondition, nil)
	}
	return connect.NewResponse(&proto.ApproveProductionResponse{}), nil
}

// ResearchPaperTradingHandler exports the handler for server wiring.
type ResearchPaperTradingHandler = researchPaperTradingHandler

// NewResearchPaperTradingHandler creates a handler for server wiring.
func NewResearchPaperTradingHandler(svc researchsvc.PaperTradingBridge) *researchPaperTradingHandler {
	return &researchPaperTradingHandler{svc: svc}
}
