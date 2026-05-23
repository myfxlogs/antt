package connect

import (
	"context"

	"connectrpc.com/connect"

	proto "anttrader/gen/proto"
)

// researchTaskHandler implements ResearchTaskServiceHandler as a stub.
// Task routing is handled by the backend worker infrastructure.
type researchTaskHandler struct{}

func (h *researchTaskHandler) ListResearchTasks(
	ctx context.Context, req *connect.Request[proto.ListResearchTasksRequest],
) (*connect.Response[proto.ListResearchTasksResponse], error) {
	return connect.NewResponse(&proto.ListResearchTasksResponse{Tasks: nil}), nil
}

func (h *researchTaskHandler) GetResearchTask(
	ctx context.Context, req *connect.Request[proto.GetResearchTaskRequest],
) (*connect.Response[proto.GetResearchTaskResponse], error) {
	return connect.NewResponse(&proto.GetResearchTaskResponse{}), nil
}

func (h *researchTaskHandler) CancelResearchTask(
	ctx context.Context, req *connect.Request[proto.CancelResearchTaskRequest],
) (*connect.Response[proto.CancelResearchTaskResponse], error) {
	return connect.NewResponse(&proto.CancelResearchTaskResponse{
		Task: &proto.ResearchTask{TaskId: req.Msg.TaskId, Status: proto.ResearchTaskStatus_RESEARCH_TASK_STATUS_CANCELLED},
	}), nil
}

func (h *researchTaskHandler) StreamResearchTaskEvents(
	ctx context.Context, req *connect.Request[proto.StreamResearchTaskEventsRequest],
	stream *connect.ServerStream[proto.ResearchTaskEvent],
) error {
	return connect.NewError(connect.CodeUnimplemented, nil)
}

// ResearchTaskHandler exports the handler for server wiring.
type ResearchTaskHandler = researchTaskHandler

// NewResearchTaskHandler creates a handler for server wiring.
func NewResearchTaskHandler() *researchTaskHandler {
	return &researchTaskHandler{}
}
