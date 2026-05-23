package interceptor

import "strings"

// agentTokenProcedureForbidden blocks high-privilege surfaces for Bearer `agt_…` tokens (P4 §13.3)。
func agentTokenProcedureForbidden(proc string) bool {
	if proc == "" {
		return false
	}
	p := strings.ToLower(proc)
	blocked := []string{
		"tradingservice",
		"autotradingservice",
		"adminuserservice",
		"adminaccountservice",
		"admintradingservice",
		"adminconfigservice",
		"adminlogservice",
		"adminsystemservice",
		"agenttokenservice",
		"authservice",
	}
	for _, b := range blocked {
		if strings.Contains(p, b) {
			return true
		}
	}
	return false
}
