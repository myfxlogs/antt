package model

import v1 "anttrader/gen/proto"

const (
	RiskDecisionAllow  = "allow"
	RiskDecisionReject = "reject"

	RiskDecisionSourceManual    = "manual"
	RiskDecisionSourceAuto      = "auto"
	RiskDecisionSourceSchedule  = "schedule"
	RiskDecisionSourceBacktest  = "backtest"
	RiskDecisionSourceTemplate  = "template"
	RiskDecisionSourceExecution = "execution"
)

type RiskDecision struct {
	Decision        string                 `json:"decision"`
	Allowed         bool                   `json:"allowed"`
	Source          string                 `json:"source"`
	Code            string                 `json:"code,omitempty"`
	Level           string                 `json:"level,omitempty"` // info | warning | reject
	Reason          string                 `json:"reason,omitempty"`
	Message         string                 `json:"message,omitempty"`      // human-readable message
	DetailsJSON     string                 `json:"details_json,omitempty"` // optional JSON details
	Retryable       bool                   `json:"retryable"`
	SuggestedAction string                 `json:"suggested_action,omitempty"` // i18n key or hint
	Context         map[string]interface{} `json:"context,omitempty"`
}

// ToProto converts the model RiskDecision to the proto v1.RiskDecision (unified type per Sprint A).
func (r *RiskDecision) ToProto() *v1.RiskDecision {
	if r == nil {
		return nil
	}
	out := &v1.RiskDecision{
		Allowed:   r.Allowed,
		Code:      r.Code,
		Message:   firstNonEmpty(r.Message, r.Reason, r.Decision),
		Retryable: r.Retryable,
	}
	out.Source = mapRiskDecisionSource(r.Source)
	out.Level = mapRiskDecisionLevel(r.Level, r.Allowed)
	if r.DetailsJSON != "" {
		out.DetailsJson = &r.DetailsJSON
	}
	if r.SuggestedAction != "" {
		out.SuggestedAction = &r.SuggestedAction
	}
	return out
}

// ToProtoSlice converts a slice of *RiskDecision to proto.
func ToProtoRiskDecisions(decisions []*RiskDecision) []*v1.RiskDecision {
	out := make([]*v1.RiskDecision, 0, len(decisions))
	for _, d := range decisions {
		if p := d.ToProto(); p != nil {
			out = append(out, p)
		}
	}
	return out
}

// RiskDecisionFromProto converts a proto v1.RiskDecision to the model RiskDecision.
func RiskDecisionFromProto(p *v1.RiskDecision) *RiskDecision {
	if p == nil {
		return nil
	}
	level := "info"
	switch p.Level {
	case v1.RiskDecisionLevel_RISK_DECISION_LEVEL_WARNING:
		level = "warning"
	case v1.RiskDecisionLevel_RISK_DECISION_LEVEL_REJECT:
		level = "reject"
	}
	source := ""
	switch p.Source {
	case v1.RiskDecisionSource_RISK_DECISION_SOURCE_TEMPLATE:
		source = RiskDecisionSourceTemplate
	case v1.RiskDecisionSource_RISK_DECISION_SOURCE_BACKTEST:
		source = RiskDecisionSourceBacktest
	case v1.RiskDecisionSource_RISK_DECISION_SOURCE_SCHEDULE:
		source = RiskDecisionSourceSchedule
	case v1.RiskDecisionSource_RISK_DECISION_SOURCE_MANUAL:
		source = RiskDecisionSourceManual
	case v1.RiskDecisionSource_RISK_DECISION_SOURCE_AUTO:
		source = RiskDecisionSourceAuto
	case v1.RiskDecisionSource_RISK_DECISION_SOURCE_EXECUTION:
		source = RiskDecisionSourceExecution
	}
	dj := ""
	if p.DetailsJson != nil {
		dj = *p.DetailsJson
	}
	sa := ""
	if p.SuggestedAction != nil {
		sa = *p.SuggestedAction
	}
	decision := RiskDecisionAllow
	if !p.Allowed {
		decision = RiskDecisionReject
	}
	return &RiskDecision{
		Decision:        decision,
		Allowed:         p.Allowed,
		Source:          source,
		Code:            p.Code,
		Level:           level,
		Message:         p.Message,
		DetailsJSON:     dj,
		Retryable:       p.Retryable,
		SuggestedAction: sa,
	}
}

// RiskDecisionsFromProto converts a slice of proto RiskDecision to model.
func RiskDecisionsFromProto(decisions []*v1.RiskDecision) []*RiskDecision {
	out := make([]*RiskDecision, 0, len(decisions))
	for _, d := range decisions {
		if m := RiskDecisionFromProto(d); m != nil {
			out = append(out, m)
		}
	}
	return out
}

func mapRiskDecisionSource(source string) v1.RiskDecisionSource {
	switch source {
	case RiskDecisionSourceTemplate:
		return v1.RiskDecisionSource_RISK_DECISION_SOURCE_TEMPLATE
	case RiskDecisionSourceBacktest:
		return v1.RiskDecisionSource_RISK_DECISION_SOURCE_BACKTEST
	case RiskDecisionSourceSchedule:
		return v1.RiskDecisionSource_RISK_DECISION_SOURCE_SCHEDULE
	case RiskDecisionSourceManual:
		return v1.RiskDecisionSource_RISK_DECISION_SOURCE_MANUAL
	case RiskDecisionSourceAuto:
		return v1.RiskDecisionSource_RISK_DECISION_SOURCE_AUTO
	case RiskDecisionSourceExecution:
		return v1.RiskDecisionSource_RISK_DECISION_SOURCE_EXECUTION
	default:
		return v1.RiskDecisionSource_RISK_DECISION_SOURCE_UNSPECIFIED
	}
}

func mapRiskDecisionLevel(level string, allowed bool) v1.RiskDecisionLevel {
	switch level {
	case "info":
		return v1.RiskDecisionLevel_RISK_DECISION_LEVEL_INFO
	case "warning":
		return v1.RiskDecisionLevel_RISK_DECISION_LEVEL_WARNING
	case "reject":
		return v1.RiskDecisionLevel_RISK_DECISION_LEVEL_REJECT
	default:
		if !allowed {
			return v1.RiskDecisionLevel_RISK_DECISION_LEVEL_REJECT
		}
		return v1.RiskDecisionLevel_RISK_DECISION_LEVEL_INFO
	}
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if v != "" {
			return v
		}
	}
	return ""
}

func NewRiskDecision(allowed bool, source, code, reason string, retryable bool) *RiskDecision {
	decision := RiskDecisionReject
	level := "reject"
	if allowed {
		decision = RiskDecisionAllow
		level = "info"
	}
	return &RiskDecision{Decision: decision, Allowed: allowed, Source: source, Code: code, Level: level, Reason: reason, Retryable: retryable}
}

func AllowRiskDecision(source string) *RiskDecision {
	return NewRiskDecision(true, source, "OK", "", false)
}

func RejectRiskDecision(source, code, reason string, retryable bool) *RiskDecision {
	return NewRiskDecision(false, source, code, reason, retryable)
}

func (r *RiskCheckResult) SetDecision(decision *RiskDecision) {
	if r == nil || decision == nil {
		return
	}
	r.Decision = decision
	r.Allowed = decision.Allowed
	r.IsWithinLimits = decision.Allowed
	if decision.Reason != "" {
		r.Reason = decision.Reason
	}
}
