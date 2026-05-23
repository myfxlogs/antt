package interceptor

import "testing"

func TestParseKnownDisabledFeatureTokens(t *testing.T) {
	got := ParseKnownDisabledFeatureTokens(" strategy_experiment , unknown , debate_v2 ")
	if len(got) != 2 {
		t.Fatalf("want 2 tokens, got %d", len(got))
	}
	if _, ok := got["strategy_experiment"]; !ok {
		t.Fatal("missing strategy_experiment")
	}
	if _, ok := got["debate_v2"]; !ok {
		t.Fatal("missing debate_v2")
	}
}

func TestProcedureBlockedFor(t *testing.T) {
	toks := ParseKnownDisabledFeatureTokens("strategy_experiment,debate_v2")
	cases := []struct {
		proc string
		want bool
	}{
		{"/antrader.v1.StrategyExperimentService/ListRuns", true},
		{"/antrader.v1.DebateV2Service/Foo", true},
		{"/antrader.v1.DebateV2StreamService/Foo", true},
		{"/antrader.v1.AuthService/Login", false},
		{"/antrader.v1.StrategyService/List", false},
	}
	for _, tc := range cases {
		if got := ProcedureBlockedFor(tc.proc, toks); got != tc.want {
			t.Errorf("%q: got %v want %v", tc.proc, got, tc.want)
		}
	}
}
