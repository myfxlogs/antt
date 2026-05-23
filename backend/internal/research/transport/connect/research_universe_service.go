package connect

import (
	"context"

	"connectrpc.com/connect"
	"github.com/google/uuid"

	proto "anttrader/gen/proto"
	researchsvc "anttrader/internal/research/service"
)

type researchUniverseHandler struct {
	svc researchsvc.UniverseService
}

func (h *researchUniverseHandler) CreateUniverse(
	ctx context.Context, req *connect.Request[proto.CreateUniverseRequest],
) (*connect.Response[proto.CreateUniverseResponse], error) {
	userID := mustUserID(ctx)
	u, err := h.svc.Create(ctx, userID, req.Msg.Name, req.Msg.Spec)
	if err != nil {
		return nil, err
	}
	return connect.NewResponse(&proto.CreateUniverseResponse{Universe: u}), nil
}

func (h *researchUniverseHandler) UpdateUniverse(
	ctx context.Context, req *connect.Request[proto.UpdateUniverseRequest],
) (*connect.Response[proto.UpdateUniverseResponse], error) {
	userID := mustUserID(ctx)
	uid, _ := uuid.Parse(req.Msg.UniverseId)
	u, err := h.svc.Update(ctx, userID, uid, req.Msg.Name, req.Msg.Spec)
	if err != nil {
		return nil, err
	}
	return connect.NewResponse(&proto.UpdateUniverseResponse{Universe: u}), nil
}

func (h *researchUniverseHandler) DeleteUniverse(
	ctx context.Context, req *connect.Request[proto.DeleteUniverseRequest],
) (*connect.Response[proto.DeleteUniverseResponse], error) {
	userID := mustUserID(ctx)
	uid, _ := uuid.Parse(req.Msg.UniverseId)
	if err := h.svc.Delete(ctx, userID, uid); err != nil {
		return nil, err
	}
	return connect.NewResponse(&proto.DeleteUniverseResponse{}), nil
}

func (h *researchUniverseHandler) ListUniverses(
	ctx context.Context, req *connect.Request[proto.ListUniversesRequest],
) (*connect.Response[proto.ListUniversesResponse], error) {
	userID := mustUserID(ctx)
	universes, err := h.svc.List(ctx, userID, int(req.Msg.Limit), int(req.Msg.Offset))
	if err != nil {
		return nil, err
	}
	return connect.NewResponse(&proto.ListUniversesResponse{Universes: universes}), nil
}

func (h *researchUniverseHandler) GetUniverse(
	ctx context.Context, req *connect.Request[proto.GetUniverseRequest],
) (*connect.Response[proto.GetUniverseResponse], error) {
	userID := mustUserID(ctx)
	uid, _ := uuid.Parse(req.Msg.UniverseId)
	u, err := h.svc.Get(ctx, userID, uid)
	if err != nil {
		return nil, err
	}
	return connect.NewResponse(&proto.GetUniverseResponse{Universe: u}), nil
}

func (h *researchUniverseHandler) ResolveUniverse(
	ctx context.Context, req *connect.Request[proto.ResolveUniverseRequest],
) (*connect.Response[proto.ResolveUniverseResponse], error) {
	userID := mustUserID(ctx)
	uid, _ := uuid.Parse(req.Msg.UniverseId)
	symbols, err := h.svc.Resolve(ctx, userID, uid)
	if err != nil {
		return nil, err
	}
	return connect.NewResponse(&proto.ResolveUniverseResponse{Symbols: symbols}), nil
}

// ResearchUniverseHandler exports the handler for server wiring.
type ResearchUniverseHandler = researchUniverseHandler

// NewResearchUniverseHandler creates a handler for server wiring.
func NewResearchUniverseHandler(svc researchsvc.UniverseService) *researchUniverseHandler {
	return &researchUniverseHandler{svc: svc}
}
