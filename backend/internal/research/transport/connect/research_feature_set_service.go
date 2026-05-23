package connect

import (
	"context"

	"connectrpc.com/connect"

	proto "anttrader/gen/proto"
)

// researchFeatureSetHandler implements ResearchFeatureSetServiceHandler as a stub.
type researchFeatureSetHandler struct{}

func (h *researchFeatureSetHandler) CreateFeatureSet(
	ctx context.Context, req *connect.Request[proto.CreateFeatureSetRequest],
) (*connect.Response[proto.CreateFeatureSetResponse], error) {
	return connect.NewResponse(&proto.CreateFeatureSetResponse{}), nil
}

func (h *researchFeatureSetHandler) UpdateFeatureSet(
	ctx context.Context, req *connect.Request[proto.UpdateFeatureSetRequest],
) (*connect.Response[proto.UpdateFeatureSetResponse], error) {
	return connect.NewResponse(&proto.UpdateFeatureSetResponse{}), nil
}

func (h *researchFeatureSetHandler) ListFeatureSets(
	ctx context.Context, req *connect.Request[proto.ListFeatureSetsRequest],
) (*connect.Response[proto.ListFeatureSetsResponse], error) {
	return connect.NewResponse(&proto.ListFeatureSetsResponse{}), nil
}

func (h *researchFeatureSetHandler) GetFeatureSet(
	ctx context.Context, req *connect.Request[proto.GetFeatureSetRequest],
) (*connect.Response[proto.GetFeatureSetResponse], error) {
	return connect.NewResponse(&proto.GetFeatureSetResponse{}), nil
}

func (h *researchFeatureSetHandler) ApproveFeatureSet(
	ctx context.Context, req *connect.Request[proto.ApproveFeatureSetRequest],
) (*connect.Response[proto.ApproveFeatureSetResponse], error) {
	return connect.NewResponse(&proto.ApproveFeatureSetResponse{}), nil
}

func (h *researchFeatureSetHandler) DeprecateFeatureSet(
	ctx context.Context, req *connect.Request[proto.DeprecateFeatureSetRequest],
) (*connect.Response[proto.DeprecateFeatureSetResponse], error) {
	return connect.NewResponse(&proto.DeprecateFeatureSetResponse{}), nil
}

// ResearchFeatureSetHandler exports the handler for server wiring.
type ResearchFeatureSetHandler = researchFeatureSetHandler

// NewResearchFeatureSetHandler creates a handler for server wiring.
func NewResearchFeatureSetHandler() *researchFeatureSetHandler {
	return &researchFeatureSetHandler{}
}
