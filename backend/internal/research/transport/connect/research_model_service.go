package connect

import (
	"context"

	"connectrpc.com/connect"

	proto "anttrader/gen/proto"
	researchsvc "anttrader/internal/research/service"
)

type researchModelHandler struct {
	svc researchsvc.ModelRegistry
}

func (h *researchModelHandler) TrainModel(
	ctx context.Context, req *connect.Request[proto.TrainModelRequest],
) (*connect.Response[proto.TrainModelResponse], error) {
	userID := mustUserID(ctx)
	taskID, err := h.svc.TrainModel(ctx, userID, req.Msg)
	if err != nil {
		return nil, err
	}
	return connect.NewResponse(&proto.TrainModelResponse{TaskId: taskID}), nil
}

func (h *researchModelHandler) StreamTrainEvents(
	ctx context.Context, req *connect.Request[proto.StreamTrainEventsRequest],
	stream *connect.ServerStream[proto.TrainEvent],
) error {
	return connect.NewError(connect.CodeUnimplemented, nil)
}

func (h *researchModelHandler) ListModels(
	ctx context.Context, req *connect.Request[proto.ListModelsRequest],
) (*connect.Response[proto.ListModelsResponse], error) {
	status := proto.ModelStatus_MODEL_STATUS_UNSPECIFIED
	if req.Msg.Status != nil {
		status = *req.Msg.Status
	}
	models, err := h.svc.ListModels(ctx, status, int(req.Msg.Limit), int(req.Msg.Offset))
	if err != nil {
		return nil, err
	}
	return connect.NewResponse(&proto.ListModelsResponse{Models: models}), nil
}

func (h *researchModelHandler) GetModel(
	ctx context.Context, req *connect.Request[proto.GetModelRequest],
) (*connect.Response[proto.GetModelResponse], error) {
	version := ""
	if req.Msg.Version != nil {
		version = *req.Msg.Version
	}
	m, err := h.svc.GetModel(ctx, req.Msg.ModelId, version)
	if err != nil {
		return nil, err
	}
	return connect.NewResponse(&proto.GetModelResponse{Model: m}), nil
}

func (h *researchModelHandler) PromoteModel(
	ctx context.Context, req *connect.Request[proto.PromoteModelRequest],
) (*connect.Response[proto.PromoteModelResponse], error) {
	m, err := h.svc.PromoteModel(ctx, req.Msg.ModelId)
	if err != nil {
		return nil, err
	}
	return connect.NewResponse(&proto.PromoteModelResponse{Model: m}), nil
}

func (h *researchModelHandler) RollbackModel(
	ctx context.Context, req *connect.Request[proto.RollbackModelRequest],
) (*connect.Response[proto.RollbackModelResponse], error) {
	m, err := h.svc.RollbackModel(ctx, req.Msg.ModelId)
	if err != nil {
		return nil, err
	}
	return connect.NewResponse(&proto.RollbackModelResponse{Model: m}), nil
}

func (h *researchModelHandler) ShadowModel(
	ctx context.Context, req *connect.Request[proto.ShadowModelRequest],
) (*connect.Response[proto.ShadowModelResponse], error) {
	m, err := h.svc.ShadowModel(ctx, req.Msg.ModelId)
	if err != nil {
		return nil, err
	}
	return connect.NewResponse(&proto.ShadowModelResponse{Model: m}), nil
}

func (h *researchModelHandler) CompareModels(
	ctx context.Context, req *connect.Request[proto.CompareModelsRequest],
) (*connect.Response[proto.CompareModelsResponse], error) {
	comparison, err := h.svc.CompareModels(ctx, req.Msg.ModelIds)
	if err != nil {
		return nil, err
	}
	return connect.NewResponse(&proto.CompareModelsResponse{ComparisonJson: comparison}), nil
}

// ResearchModelHandler exports the handler for server wiring.
type ResearchModelHandler = researchModelHandler

// NewResearchModelHandler creates a handler for server wiring.
func NewResearchModelHandler(svc researchsvc.ModelRegistry) *researchModelHandler {
	return &researchModelHandler{svc: svc}
}
