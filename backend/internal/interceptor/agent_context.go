package interceptor

import (
	"context"
	"fmt"

	"connectrpc.com/connect"
)

const agentTokenIDKey contextKey = "agent_token_id"
const agentTokenNameKey contextKey = "agent_token_display_name"
const agentPaperOnlyKey contextKey = "agent_paper_only"
const agentAccountAllowlistKey contextKey = "agent_account_allowlist"
const agentSymbolAllowlistKey contextKey = "agent_symbol_allowlist"
const agentRateLimitKey contextKey = "agent_rate_limit_per_min"
const agentScopesKey contextKey = "agent_scopes"

func GetAgentTokenID(ctx context.Context) string {
	if v, ok := ctx.Value(agentTokenIDKey).(string); ok {
		return v
	}
	return ""
}

func GetAgentTokenDisplayName(ctx context.Context) string {
	if v, ok := ctx.Value(agentTokenNameKey).(string); ok {
		return v
	}
	return ""
}

// AgentEnforcement holds agent-token-level enforcement data stored in context (Sprint C).
type AgentEnforcement struct {
	PaperOnly        bool
	AccountAllowlist []string
	SymbolAllowlist  []string
	RateLimitPerMin  int32
	Scopes           []string
	TokenID          string
	TokenName        string
}

func GetAgentEnforcement(ctx context.Context) *AgentEnforcement {
	tid := GetAgentTokenID(ctx)
	if tid == "" {
		return nil
	}
	e := &AgentEnforcement{
		TokenID:   tid,
		TokenName: GetAgentTokenDisplayName(ctx),
	}
	if v, ok := ctx.Value(agentPaperOnlyKey).(bool); ok {
		e.PaperOnly = v
	}
	if v, ok := ctx.Value(agentAccountAllowlistKey).([]string); ok {
		e.AccountAllowlist = v
	}
	if v, ok := ctx.Value(agentSymbolAllowlistKey).([]string); ok {
		e.SymbolAllowlist = v
	}
	if v, ok := ctx.Value(agentRateLimitKey).(int32); ok {
		e.RateLimitPerMin = v
	}
	if v, ok := ctx.Value(agentScopesKey).([]string); ok {
		e.Scopes = v
	}
	return e
}

// IsAgentPaperOnly returns true if the request is from an agent token with paper_only=true.
func IsAgentPaperOnly(ctx context.Context) bool {
	if v, ok := ctx.Value(agentPaperOnlyKey).(bool); ok {
		return v
	}
	return false
}

// CheckAgentAccountAllowed returns true if accountID is in the agent's account_allowlist.
// An empty allowlist means all accounts are allowed.
func CheckAgentAccountAllowed(ctx context.Context, accountID string) bool {
	allowlist, ok := ctx.Value(agentAccountAllowlistKey).([]string)
	if !ok || len(allowlist) == 0 {
		return true // empty allowlist = allow all
	}
	for _, a := range allowlist {
		if a == accountID {
			return true
		}
	}
	return false
}

// CheckAgentSymbolAllowed returns true if symbol is in the agent's symbol_allowlist.
// An empty allowlist means all symbols are allowed.
func CheckAgentSymbolAllowed(ctx context.Context, symbol string) bool {
	allowlist, ok := ctx.Value(agentSymbolAllowlistKey).([]string)
	if !ok || len(allowlist) == 0 {
		return true
	}
	for _, s := range allowlist {
		if s == symbol {
			return true
		}
	}
	return false
}

// RequireAgentAccountAllowed returns PermissionDenied if the agent token has an account
// allowlist and accountID is not in it. Returns nil when allowed or not an agent token.
func RequireAgentAccountAllowed(ctx context.Context, accountID string) error {
	if GetAgentTokenID(ctx) == "" {
		return nil
	}
	if !CheckAgentAccountAllowed(ctx, accountID) {
		return connect.NewError(connect.CodePermissionDenied,
			fmt.Errorf("agent token not authorized for account %q", accountID))
	}
	return nil
}

// RequireAgentSymbolAllowed returns PermissionDenied if the agent token has a symbol
// allowlist and symbol is not in it. Returns nil when allowed or not an agent token.
func RequireAgentSymbolAllowed(ctx context.Context, symbol string) error {
	if GetAgentTokenID(ctx) == "" {
		return nil
	}
	if !CheckAgentSymbolAllowed(ctx, symbol) {
		return connect.NewError(connect.CodePermissionDenied,
			fmt.Errorf("agent token not authorized for symbol %q", symbol))
	}
	return nil
}

func storeAgentEnforcementContext(ctx context.Context, paperOnly bool, accountAllowlist, symbolAllowlist, scopes []string, rateLimit int32) context.Context {
	ctx = context.WithValue(ctx, agentPaperOnlyKey, paperOnly)
	ctx = context.WithValue(ctx, agentAccountAllowlistKey, accountAllowlist)
	ctx = context.WithValue(ctx, agentSymbolAllowlistKey, symbolAllowlist)
	ctx = context.WithValue(ctx, agentRateLimitKey, rateLimit)
	ctx = context.WithValue(ctx, agentScopesKey, scopes)
	return ctx
}
