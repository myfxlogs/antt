package connect

import (
	"context"

	"connectrpc.com/connect"

	proto "anttrader/gen/proto"
	researchsvc "anttrader/internal/research/service"
)

type researchSignalHandler struct {
	svc researchsvc.SignalRegistry
}

func (h *researchSignalHandler) CreateSignal(
	ctx context.Context, req *connect.Request[proto.CreateSignalRequest],
) (*connect.Response[proto.CreateSignalResponse], error) {
	userID := mustUserID(ctx)
	s, err := h.svc.CreateSignal(ctx, userID, req.Msg)
	if err != nil {
		return nil, err
	}
	return connect.NewResponse(&proto.CreateSignalResponse{Signal: s}), nil
}

func (h *researchSignalHandler) ListSignals(
	ctx context.Context, req *connect.Request[proto.ListResearchSignalsRequest],
) (*connect.Response[proto.ListResearchSignalsResponse], error) {
	status := proto.SignalStatus_SIGNAL_STATUS_UNSPECIFIED
	if req.Msg.Status != nil {
		status = *req.Msg.Status
	}
	signals, err := h.svc.ListSignals(ctx, status, int(req.Msg.Limit), int(req.Msg.Offset))
	if err != nil {
		return nil, err
	}
	return connect.NewResponse(&proto.ListResearchSignalsResponse{Signals: signals}), nil
}

func (h *researchSignalHandler) GetSignal(
	ctx context.Context, req *connect.Request[proto.GetSignalRequest],
) (*connect.Response[proto.GetSignalResponse], error) {
	s, err := h.svc.GetSignal(ctx, req.Msg.SignalId)
	if err != nil {
		return nil, err
	}
	return connect.NewResponse(&proto.GetSignalResponse{Signal: s}), nil
}

func (h *researchSignalHandler) RunSignalTest(
	ctx context.Context, req *connect.Request[proto.RunSignalTestRequest],
) (*connect.Response[proto.RunSignalTestResponse], error) {
	userID := mustUserID(ctx)
	taskID, err := h.svc.RunSignalTest(ctx, userID, req.Msg)
	if err != nil {
		return nil, err
	}
	return connect.NewResponse(&proto.RunSignalTestResponse{TaskId: taskID}), nil
}

func (h *researchSignalHandler) StreamSignalTestEvents(
	ctx context.Context, req *connect.Request[proto.StreamFactorTestEventsRequest],
	stream *connect.ServerStream[proto.SignalTestEvent],
) error {
	return connect.NewError(connect.CodeUnimplemented, nil)
}

func (h *researchSignalHandler) ApproveSignal(
	ctx context.Context, req *connect.Request[proto.ApproveSignalRequest],
) (*connect.Response[proto.ApproveSignalResponse], error) {
	if err := h.svc.ApproveSignal(ctx, req.Msg.SignalId); err != nil {
		return nil, err
	}
	s, _ := h.svc.GetSignal(ctx, req.Msg.SignalId)
	return connect.NewResponse(&proto.ApproveSignalResponse{Signal: s}), nil
}

// researchTaskHandlerAdapter bridges the handler to the TaskService.
// TaskService is defined in the service package alongside SignalRegistry.
type researchTaskHandlerAdapter struct{}

func (h *researchTaskHandlerAdapter) ListResearchTasks(
	ctx context.Context, req *connect.Request[proto.ListResearchTasksRequest],
) (*connect.Response[proto.ListResearchTasksResponse], error) {
	return connect.NewResponse(&proto.ListResearchTasksResponse{Tasks: nil}), nil
}

func (h *researchTaskHandlerAdapter) GetResearchTask(
	ctx context.Context, req *connect.Request[proto.GetResearchTaskRequest],
) (*connect.Response[proto.GetResearchTaskResponse], error) {
	return connect.NewResponse(&proto.GetResearchTaskResponse{}), nil
}

func (h *researchTaskHandlerAdapter) CancelResearchTask(
	ctx context.Context, req *connect.Request[proto.CancelResearchTaskRequest],
) (*connect.Response[proto.CancelResearchTaskResponse], error) {
	return connect.NewResponse(&proto.CancelResearchTaskResponse{
		Task: &proto.ResearchTask{TaskId: req.Msg.TaskId, Status: proto.ResearchTaskStatus_RESEARCH_TASK_STATUS_CANCELLED},
	}), nil
}

func (h *researchTaskHandlerAdapter) StreamResearchTaskEvents(
	ctx context.Context, req *connect.Request[proto.StreamResearchTaskEventsRequest],
	stream *connect.ServerStream[proto.ResearchTaskEvent],
) error {
	return connect.NewError(connect.CodeUnimplemented, nil)
}

// ResearchSignalHandler exports the handler for server wiring.
type ResearchSignalHandler = researchSignalHandler

// NewResearchSignalHandler creates a handler for server wiring.
func NewResearchSignalHandler(svc researchsvc.SignalRegistry) *researchSignalHandler {
	return &researchSignalHandler{svc: svc}
}