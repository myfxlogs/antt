package interceptor

import (
	"context"
	"errors"

	"connectrpc.com/connect"
)

// FeatureGateInterceptor rejects Connect calls when ProcedureBlocked(procedure) is true.
type FeatureGateInterceptor struct{}

func NewFeatureGateInterceptor() *FeatureGateInterceptor {
	return &FeatureGateInterceptor{}
}

func (*FeatureGateInterceptor) WrapUnary(next connect.UnaryFunc) connect.UnaryFunc {
	return func(ctx context.Context, req connect.AnyRequest) (connect.AnyResponse, error) {
		if ProcedureBlocked(req.Spec().Procedure) {
			return nil, connect.NewError(connect.CodeFailedPrecondition, errors.New("feature disabled"))
		}
		return next(ctx, req)
	}
}

func (*FeatureGateInterceptor) WrapStreamingClient(next connect.StreamingClientFunc) connect.StreamingClientFunc {
	return func(ctx context.Context, spec connect.Spec) connect.StreamingClientConn {
		return next(ctx, spec)
	}
}

func (*FeatureGateInterceptor) WrapStreamingHandler(next connect.StreamingHandlerFunc) connect.StreamingHandlerFunc {
	return func(ctx context.Context, conn connect.StreamingHandlerConn) error {
		if ProcedureBlocked(conn.Spec().Procedure) {
			return connect.NewError(connect.CodeFailedPrecondition, errors.New("feature disabled"))
		}
		return next(ctx, conn)
	}
}
