package service

import (
	"testing"
)

func TestRegimeFitQDStyle_TrendUsesSharpeReturn(t *testing.T) {
	comp := map[string]any{
		"sharpe_part":        60.0,
		"return_part":        40.0,
		"win_rate_part":      50.0,
		"drawdown_part":      70.0,
		"profit_factor_part": 55.0,
	}
	got := RegimeFitQDStyle("trend_up", comp)
	want := 50.0 // 60*0.5 + 40*0.5
	if got != want {
		t.Fatalf("RegimeFitQDStyle trend_up = %v want %v", got, want)
	}
}

func TestBlendExperimentOverall_QDWeights(t *testing.T) {
	got := BlendExperimentOverall(80.0, 50.0)
	want := 76.4 // 80*0.88 + 50*0.12 = 70.4 + 6.0
	if got != want {
		t.Fatalf("BlendExperimentOverall = %v want %v", got, want)
	}
}

func TestRegimeFitQDStyle_EmptyRegimeNeutral(t *testing.T) {
	if v := RegimeFitQDStyle("", map[string]any{"sharpe_part": 99.0}); v != 50.0 {
		t.Fatalf("empty regime want 50 got %v", v)
	}
}
