package connect

import (
	"context"

	"connectrpc.com/connect"

	proto "anttrader/gen/proto"
	researchsvc "anttrader/internal/research/service"
)

type researchLineageHandler struct {
	svc researchsvc.LineageService
}

func (h *researchLineageHandler) TraceLineage(
	ctx context.Context, req *connect.Request[proto.TraceLineageRequest],
) (*connect.Response[proto.TraceLineageResponse], error) {
	graph, err := h.svc.TraceLineage(ctx, req.Msg.SubjectKind, req.Msg.SubjectId)
	if err != nil {
		return nil, err
	}
	nodes := make([]*proto.LineageNode, 0, len(graph.Nodes))
	for _, n := range graph.Nodes {
		nodes = append(nodes, &proto.LineageNode{
			Id:           n.ID,
			Kind:         n.Kind,
			Name:         n.Name,
			UpstreamHash: n.UpstreamHash,
			DataHash:     n.DataHash,
			GitCommit:    n.GitCommit,
		})
	}
	edges := make([]*proto.LineageEdge, 0, len(graph.Edges))
	for _, e := range graph.Edges {
		edges = append(edges, &proto.LineageEdge{FromId: e.FromID, ToId: e.ToID})
	}
	return connect.NewResponse(&proto.TraceLineageResponse{Nodes: nodes, Edges: edges}), nil
}

func (h *researchLineageHandler) DetectDrift(
	ctx context.Context, req *connect.Request[proto.DetectDriftRequest],
) (*connect.Response[proto.DetectDriftResponse], error) {
	drifted, details, err := h.svc.DetectDrift(ctx, req.Msg.SubjectKind, req.Msg.SubjectId)
	if err != nil {
		return nil, err
	}
	return connect.NewResponse(&proto.DetectDriftResponse{
		DriftDetected: drifted,
		DriftDetails:  details,
	}), nil
}

// ResearchLineageHandler exports the handler for server wiring.
type ResearchLineageHandler = researchLineageHandler

// NewResearchLineageHandler creates a handler for server wiring.
func NewResearchLineageHandler(svc researchsvc.LineageService) *researchLineageHandler {
	return &researchLineageHandler{svc: svc}
}
