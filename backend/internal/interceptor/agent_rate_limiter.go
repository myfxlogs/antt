package interceptor

import (
	"context"
	"sync"
	"sync/atomic"
	"time"

	"connectrpc.com/connect"
)

// AgentRateLimiter enforces per-agent-token request rate limits (Sprint C).
// Uses a simple sliding-window counter in memory.
type AgentRateLimiter struct {
	mu     sync.Mutex
	tokens map[string]*rateLimitState
}

type rateLimitState struct {
	count    atomic.Int64
	windowAt atomic.Int64 // unix seconds of window start
}

func NewAgentRateLimiter() *AgentRateLimiter {
	return &AgentRateLimiter{
		tokens: make(map[string]*rateLimitState),
	}
}

// Allow checks whether the agent token (identified by tokenID) is within its per-minute limit.
// Returns true if allowed, false if rate-limited.
func (rl *AgentRateLimiter) Allow(tokenID string, limitPerMin int32) bool {
	if limitPerMin <= 0 {
		return true
	}
	now := time.Now().Unix()
	window := now / 60

	rl.mu.Lock()
	st, ok := rl.tokens[tokenID]
	if !ok {
		st = &rateLimitState{}
		st.windowAt.Store(window)
		rl.tokens[tokenID] = st
	}
	rl.mu.Unlock()

	curWindow := st.windowAt.Load()
	if curWindow < window {
		// New window — reset counter.
		if st.windowAt.CompareAndSwap(curWindow, window) {
			st.count.Store(0)
		}
	}
	return st.count.Add(1) <= int64(limitPerMin)
}

// WrapUnary attaches rate-limit enforcement for agent tokens.
func (rl *AgentRateLimiter) WrapUnary(next connect.UnaryFunc) connect.UnaryFunc {
	return func(ctx context.Context, req connect.AnyRequest) (connect.AnyResponse, error) {
		enf := GetAgentEnforcement(ctx)
		if enf != nil && enf.RateLimitPerMin > 0 {
			if !rl.Allow(enf.TokenID, enf.RateLimitPerMin) {
				return nil, connect.NewError(connect.CodeResourceExhausted,
					&rateLimitError{Message: "agent token rate limit exceeded"})
			}
		}
		return next(ctx, req)
	}
}

// WrapStreamingHandler attaches rate-limit enforcement for agent tokens on streams.
func (rl *AgentRateLimiter) WrapStreamingHandler(next connect.StreamingHandlerFunc) connect.StreamingHandlerFunc {
	return func(ctx context.Context, conn connect.StreamingHandlerConn) error {
		enf := GetAgentEnforcement(ctx)
		if enf != nil && enf.RateLimitPerMin > 0 {
			if !rl.Allow(enf.TokenID, enf.RateLimitPerMin) {
				return connect.NewError(connect.CodeResourceExhausted,
					&rateLimitError{Message: "agent token rate limit exceeded"})
			}
		}
		return next(ctx, conn)
	}
}

func (*AgentRateLimiter) WrapStreamingClient(next connect.StreamingClientFunc) connect.StreamingClientFunc {
	return func(ctx context.Context, spec connect.Spec) connect.StreamingClientConn {
		return next(ctx, spec)
	}
}

type rateLimitError struct {
	Message string `json:"message"`
}

func (e *rateLimitError) Error() string { return e.Message }
