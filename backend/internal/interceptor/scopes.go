package interceptor

import (
	"context"
	"fmt"
	"strings"

	"connectrpc.com/connect"
)

// Standard API key scopes (industry standard naming)
const (
	ScopeMarketRead    = "market:read"
	ScopeTradeRead     = "trade:read"
	ScopeTradeWrite    = "trade:write"
	ScopeAccountRead   = "account:read"
	ScopeAccountWrite  = "account:write"
	ScopeStrategyRun   = "strategy:run"
	ScopeStreamEvents  = "stream:events"
	ScopeStreamQuotes  = "stream:quotes"
	ScopeStreamOrders  = "stream:orders"
	ScopeStreamProfits = "stream:profits"
)

// Agent token scopes (P4 §13.3). Each maps to a set of allowed procedure families.
const (
	AgentScopeRead     = "R"  // read-only market/account/template/backtest data
	AgentScopeBacktest = "B"  // start backtest runs & experiments
	AgentScopeWrite    = "W"  // strategy IDE validate/write draft
	AgentScopeAI       = "AI" // AI service procedures
)

// agentScopeProcedureAllowlist maps agent scopes to procedure patterns that the scope unlocks.
// Patterns are matched case-insensitively against the full Connect procedure string.
func agentScopeProcedureAllowlist() map[string][]string {
	return map[string][]string{
		AgentScopeRead: {
			"marketservice",
			"accountservice",
			"strategyservice",       // list/get templates
			"pythonstrategyservice", // get backtest results
			"marketregimeservice",
			"objective_score_service",
			"schedulehealthservice",
			"backtestrunqueryservice",
			"klinecacheservice",
			"onboardingservice",
		},
		AgentScopeBacktest: {
			"pythonstrategyservice/startbacktest",
			"strategyexperimentservice",
		},
		AgentScopeWrite: {
			"strategyideservice",
			"codeassistservice",
		},
		AgentScopeAI: {
			"aiservice",
			"systemaiservice",
			"aidebateservice",
			"debate_v2_service",
			"aichatservice",
		},
	}
}

// RequireScopes checks if the current context has all required scopes.
// For agent tokens (agt_…), delegates to agent scope enforcement.
func RequireScopes(ctx context.Context, requiredScopes ...string) error {
	if !IsAPIKeyAuthenticated(ctx) {
		return nil
	}

	scopes, ok := GetAPIScopes(ctx)
	if !ok || len(scopes) == 0 {
		return newScopeError(requiredScopes, nil)
	}

	// Agent tokens use R/B/W/AI scopes — delegate to agent scope check.
	if containsAgentScope(scopes) {
		return nil // agent scope enforcement happens at the interceptor level per procedure
	}

	missing := missingScopes(scopes, requiredScopes)
	if len(missing) > 0 {
		return newScopeError(requiredScopes, scopes)
	}
	return nil
}

// containsAgentScope returns true if any of the given scopes is an agent-style scope (R, B, W, AI).
func containsAgentScope(scopes []string) bool {
	for _, s := range scopes {
		switch strings.ToUpper(strings.TrimSpace(s)) {
		case AgentScopeRead, AgentScopeBacktest, AgentScopeWrite, AgentScopeAI:
			return true
		}
	}
	return false
}

// RequireAgentScopeForProcedure checks whether the agent token's scopes cover the given procedure.
// Returns nil if allowed, or a PermissionDenied error.
// Must only be called when an agent token is present in context.
func RequireAgentScopeForProcedure(ctx context.Context, procedure string) error {
	enf := GetAgentEnforcement(ctx)
	if enf == nil {
		return nil // not an agent token
	}
	scopes := enf.Scopes
	if len(scopes) == 0 {
		return connect.NewError(connect.CodePermissionDenied,
			fmt.Errorf("agent token has no scopes; procedure %q not allowed", procedure))
	}
	allowlist := agentScopeProcedureAllowlist()
	proc := strings.ToLower(procedure)
	for _, scope := range scopes {
		patterns := allowlist[strings.ToUpper(strings.TrimSpace(scope))]
		for _, pat := range patterns {
			if strings.Contains(proc, strings.ToLower(pat)) {
				return nil
			}
		}
	}
	return connect.NewError(connect.CodePermissionDenied,
		fmt.Errorf("agent token scopes %v do not cover procedure %q", scopes, procedure))
}

// missingScopes returns required scopes not present in provided scopes.
func missingScopes(provided, required []string) []string {
	providedSet := make(map[string]bool, len(provided))
	for _, s := range provided {
		providedSet[s] = true
	}

	var missing []string
	for _, r := range required {
		if !providedSet[r] {
			missing = append(missing, r)
		}
	}
	return missing
}

// newScopeError builds a frontend-friendly permission error.
func newScopeError(required, provided []string) error {
	err := &ScopeError{
		Code:           "INSUFFICIENT_SCOPE",
		Message:        "API key lacks required scope(s)",
		RequiredScopes: required,
		ProvidedScopes: provided,
	}
	return connect.NewError(connect.CodePermissionDenied, err)
}

// ScopeError is returned when API key lacks required scopes.
type ScopeError struct {
	Code           string   `json:"code"`
	Message        string   `json:"message"`
	RequiredScopes []string `json:"required_scopes"`
	ProvidedScopes []string `json:"provided_scopes,omitempty"`
}

func (e *ScopeError) Error() string {
	if len(e.RequiredScopes) == 0 {
		return e.Message
	}
	return fmt.Sprintf("%s: requires %v", e.Message, e.RequiredScopes)
}

// HasAnyScope returns true if context has at least one of the given scopes.
func HasAnyScope(ctx context.Context, scopes ...string) bool {
	provided, ok := GetAPIScopes(ctx)
	if !ok {
		return false
	}
	providedSet := make(map[string]bool, len(provided))
	for _, s := range provided {
		providedSet[s] = true
	}
	for _, s := range scopes {
		if providedSet[s] {
			return true
		}
	}
	return false
}

// HasAllScopes returns true if context has all of the given scopes.
func HasAllScopes(ctx context.Context, scopes ...string) bool {
	provided, ok := GetAPIScopes(ctx)
	if !ok {
		return false
	}
	providedSet := make(map[string]bool, len(provided))
	for _, s := range provided {
		providedSet[s] = true
	}
	for _, s := range scopes {
		if !providedSet[s] {
			return false
		}
	}
	return true
}
