package interceptor

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"strings"
	"time"

	"connectrpc.com/connect"
	"github.com/google/uuid"

	"anttrader/internal/repository"
)

// AgentAuditInterceptor records one audit row per unary RPC when the caller used an agent token.
type AgentAuditInterceptor struct {
	Repo *repository.AgentRepository
}

func (a *AgentAuditInterceptor) WrapUnary(next connect.UnaryFunc) connect.UnaryFunc {
	return func(ctx context.Context, req connect.AnyRequest) (connect.AnyResponse, error) {
		tokID := GetAgentTokenID(ctx)
		if tokID == "" || a == nil || a.Repo == nil {
			return next(ctx, req)
		}
		start := time.Now()
		resp, err := next(ctx, req)
		dur := time.Since(start).Milliseconds()

		proc := req.Spec().Procedure
		svc, method := splitProcedure(proc)
		scopeUsed := strings.Join(firstScopesFromContext(ctx), ",")

		st := "ok"
		errCode := ""
		if err != nil {
			st = "error"
			errCode = connect.CodeOf(err).String()
		}

		sum := sha256.Sum256([]byte(proc))
		reqHash := hex.EncodeToString(sum[:])

		tool := procedureToToolName(proc)
		uid, errUID := uuid.Parse(GetUserID(ctx))
		atUUID, errAT := uuid.Parse(tokID)
		if errUID != nil || errAT != nil {
			return resp, err
		}

		row := &repository.AgentAuditLog{
			UserID:          uid,
			AgentTokenID:    &atUUID,
			AgentName:       GetAgentTokenDisplayName(ctx),
			RPCService:      svc,
			RPCMethod:       method,
			Scope:           scopeUsed,
			StatusCode:      errCode,
			RequestSummary:  "",
			ResponseSummary: "",
			DurationMS:      dur,
			ToolName:        tool,
			ScopeUsed:       scopeUsed,
			RequestHash:     reqHash,
			EntryStatus:     st,
			ErrorCode:       errCode,
		}
		bg, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		_ = a.Repo.InsertAgentAuditLog(bg, row)

		return resp, err
	}
}

func (*AgentAuditInterceptor) WrapStreamingClient(next connect.StreamingClientFunc) connect.StreamingClientFunc {
	return func(ctx context.Context, spec connect.Spec) connect.StreamingClientConn {
		return next(ctx, spec)
	}
}

func (*AgentAuditInterceptor) WrapStreamingHandler(next connect.StreamingHandlerFunc) connect.StreamingHandlerFunc {
	return next
}

func firstScopesFromContext(ctx context.Context) []string {
	if s, ok := GetAPIScopes(ctx); ok && len(s) > 0 {
		return s
	}
	return nil
}

func splitProcedure(proc string) (svc, method string) {
	proc = strings.TrimPrefix(proc, "/")
	i := strings.LastIndex(proc, "/")
	if i <= 0 || i >= len(proc)-1 {
		return proc, ""
	}
	return proc[:i], proc[i+1:]
}

func procedureToToolName(proc string) string {
	p := strings.ToLower(proc)
	switch {
	case strings.Contains(p, "marketservice") && strings.Contains(p, "getkline"):
		return "market.get_kline"
	case strings.Contains(p, "marketregimeservice") && strings.Contains(p, "detect"):
		return "market.detect_regime"
	case strings.Contains(p, "strategyservice") && strings.Contains(p, "list"):
		return "strategy.list_templates"
	case strings.Contains(p, "strategyservice") && strings.Contains(p, "get"):
		return "strategy.get_template"
	case strings.Contains(p, "strategyideservice") && strings.Contains(p, "validate"):
		return "strategy.validate_draft"
	case strings.Contains(p, "pythonstrategyservice") && strings.Contains(p, "startbacktest"):
		return "backtest.start_run"
	case strings.Contains(p, "pythonstrategyservice") && strings.Contains(p, "getbacktest"):
		return "backtest.get_result"
	case strings.Contains(p, "strategyexperimentservice") && strings.Contains(p, "submit"):
		return "experiment.submit"
	case strings.Contains(p, "strategyexperimentservice") && strings.Contains(p, "listexperimentcandidates"):
		return "experiment.get_candidates"
	default:
		_, m := splitProcedure(proc)
		return strings.TrimPrefix(strings.ToLower(m), "/")
	}
}
