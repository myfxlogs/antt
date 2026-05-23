package connect

import (
	"context"

	"connectrpc.com/connect"

	proto "anttrader/gen/proto"
	researchsvc "anttrader/internal/research/service"
)

type strategyAIContextHandler struct {
	svc researchsvc.ContextAssembler
}

func (h *strategyAIContextHandler) Assemble(
	ctx context.Context, req *connect.Request[proto.AssembleContextRequest],
) (*connect.Response[proto.StrategyAIContext], error) {
	userID := mustUserID(ctx)
	ctxVal, err := h.svc.Assemble(ctx, userID, req.Msg)
	if err != nil {
		return nil, err
	}
	return connect.NewResponse(ctxVal), nil
}

// StrategyAIContextHandler exports the handler for server wiring.
type StrategyAIContextHandler = strategyAIContextHandler

// NewStrategyAIContextHandler creates a handler for server wiring.
func NewStrategyAIContextHandler(svc researchsvc.ContextAssembler) *strategyAIContextHandler {
	return &strategyAIContextHandler{svc: svc}
}
