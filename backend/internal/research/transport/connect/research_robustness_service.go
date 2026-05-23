package connect

import (
	"context"

	"connectrpc.com/connect"

	proto "anttrader/gen/proto"
	researchsvc "anttrader/internal/research/service"
)

type researchRobustnessHandler struct {
	svc researchsvc.RobustnessService
}

func (h *researchRobustnessHandler) RunRobustness(
	ctx context.Context, req *connect.Request[proto.RunRobustnessRequest],
) (*connect.Response[proto.RunRobustnessResponse], error) {
	userID := mustUserID(ctx)
	taskID, err := h.svc.RunRobustness(ctx, userID, req.Msg)
	if err != nil {
		return nil, err
	}
	return connect.NewResponse(&proto.RunRobustnessResponse{TaskId: taskID}), nil
}

func (h *researchRobustnessHandler) StreamRobustnessEvents(
	ctx context.Context, req *connect.Request[proto.StreamRobustnessEventsRequest],
	stream *connect.ServerStream[proto.RobustnessEvent],
) error {
	return connect.NewError(connect.CodeUnimplemented, nil)
}

func (h *researchRobustnessHandler) GetRobustnessReport(
	ctx context.Context, req *connect.Request[proto.GetRobustnessReportRequest],
) (*connect.Response[proto.GetRobustnessReportResponse], error) {
	report, err := h.svc.GetReport(ctx, req.Msg.RobustnessId)
	if err != nil {
		return nil, err
	}
	return connect.NewResponse(&proto.GetRobustnessReportResponse{Report: report}), nil
}

// ResearchRobustnessHandler exports the handler for server wiring.
type ResearchRobustnessHandler = researchRobustnessHandler

// NewResearchRobustnessHandler creates a handler for server wiring.
func NewResearchRobustnessHandler(svc researchsvc.RobustnessService) *researchRobustnessHandler {
	return &researchRobustnessHandler{svc: svc}
}
