package service

import (
	"encoding/json"
	"testing"
)

func TestClassifyBacktestFailure(t *testing.T) {
	if g, w := ClassifyBacktestFailure("no kline data returned"), FailureCategoryDataError; g != w {
		t.Fatalf("data: got %q want %q", g, w)
	}
	if g, w := ClassifyBacktestFailure("SyntaxError: invalid syntax"), FailureCategoryCodeError; g != w {
		t.Fatalf("code: got %q want %q", g, w)
	}
	if g, w := ClassifyBacktestFailure("investor read-only"), FailureCategoryAccountSymbolErr; g != w {
		t.Fatalf("acct: got %q want %q", g, w)
	}
	if g, w := ClassifyBacktestFailure("python service timeout"), FailureCategoryEngineError; g != w {
		t.Fatalf("engine: got %q want %q", g, w)
	}
}

func TestSnapshotStrategyMetadataFromCode(t *testing.T) {
	code := "# @strategyType SignalStrategy\n# @name Demo\n# @description X\ndef run(c):\n  return {}\n"
	b := SnapshotStrategyMetadataFromCode(code)
	if len(b) == 0 {
		t.Fatalf("expected json metadata")
	}
	var m map[string]string
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatal(err)
	}
	if m["strategy_type"] != "SignalStrategy" || m["name"] != "Demo" {
		t.Fatalf("unexpected map %#v", m)
	}
	if SnapshotStrategyMetadataFromCode("   ") != nil {
		t.Fatalf("whitespace-only should be nil")
	}
}

func TestMarshalRiskAssessmentWire_SuggestedAction(t *testing.T) {
	b := MarshalRiskAssessmentWire(&RiskAssessmentPython{IsReliable: false, Level: "low", Score: 50})
	var w map[string]any
	if err := json.Unmarshal(b, &w); err != nil {
		t.Fatal(err)
	}
	dec, _ := w["decisions"].([]any)
	if len(dec) == 0 {
		t.Fatalf("expected decisions, got %s", string(b))
	}
	first, _ := dec[0].(map[string]any)
	if first["suggested_action"] == nil || first["suggested_action"] == "" {
		t.Fatalf("missing suggested_action: %#v", first)
	}
}

func TestComputeReproducibilityKeyStable(t *testing.T) {
	a := ComputeReproducibilityKey("abc", []byte(`{"x":1}`), []byte(`{}`), []byte(`{}`), "v1")
	b := ComputeReproducibilityKey("abc", []byte(`{"x":1}`), []byte(`{}`), []byte(`{}`), "v1")
	if a != b || len(a) != 64 {
		t.Fatalf("unexpected key %q len=%d", a, len(a))
	}
}
