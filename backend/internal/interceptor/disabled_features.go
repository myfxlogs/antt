package interceptor

import (
	"os"
	"strings"
	"sync"
)

// tokenProcedureSubstrings maps ANTTRADER_DISABLED_FEATURES / VITE_DISABLED_FEATURES tokens
// to Connect procedure name fragments (stable generated service names).
var tokenProcedureSubstrings = map[string][]string{
	"strategy_experiment": {"StrategyExperimentService"},
	"strategy_asset":      {"StrategyAssetService"},
	"market_regime":       {"MarketRegimeService"},
	"debate_v2":           {"DebateV2Service", "DebateV2StreamService"},
	"python_strategy":     {"PythonStrategyService"},
	"strategy":            {"StrategyService", "StrategyIdeService"},
	"analytics":           {"AnalyticsService"},
	"log":                 {"LogService"},
	"schedule_health":     {"ScheduleHealthService"},
	"auto_trading":        {"AutoTradingService"},
	"ai":                  {"AIService", "AIPrimaryService", "CodeAssistService", "SystemAIService", "AgentTokenService"},
	"job":                 {"JobService"},
}

// ParseKnownDisabledFeatureTokens parses a comma-separated list; unknown tokens are ignored.
func ParseKnownDisabledFeatureTokens(raw string) map[string]struct{} {
	out := make(map[string]struct{})
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return out
	}
	for _, p := range strings.Split(raw, ",") {
		t := strings.TrimSpace(strings.ToLower(p))
		if t == "" {
			continue
		}
		if _, ok := tokenProcedureSubstrings[t]; !ok {
			continue
		}
		out[t] = struct{}{}
	}
	return out
}

// ProcedureBlockedFor reports whether procedure should be rejected given disabled tokens.
func ProcedureBlockedFor(procedure string, tokens map[string]struct{}) bool {
	if len(tokens) == 0 {
		return false
	}
	for t := range tokens {
		for _, sub := range tokenProcedureSubstrings[t] {
			if strings.Contains(procedure, sub) {
				return true
			}
		}
	}
	return false
}

var (
	disabledParseOnce sync.Once
	disabledTokens    map[string]struct{}
)

func disabledTokensFromEnv() map[string]struct{} {
	disabledParseOnce.Do(func() {
		disabledTokens = ParseKnownDisabledFeatureTokens(os.Getenv("ANTTRADER_DISABLED_FEATURES"))
	})
	return disabledTokens
}

// ProcedureBlocked reports whether a Connect procedure should be rejected as disabled.
func ProcedureBlocked(procedure string) bool {
	return ProcedureBlockedFor(procedure, disabledTokensFromEnv())
}

// DebateV2SSEDisabled is true when debate_v2 is listed in ANTTRADER_DISABLED_FEATURES.
func DebateV2SSEDisabled() bool {
	_, ok := disabledTokensFromEnv()["debate_v2"]
	return ok
}
