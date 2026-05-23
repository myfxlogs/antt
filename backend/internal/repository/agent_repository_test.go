package repository

import (
	"testing"
)

func TestNormalizeAgentScopes_DedupAndDropTrade(t *testing.T) {
	in := []string{" R ", "r", "B", "T", "TRADE", "W", ""}
	got := NormalizeAgentScopes(in)
	want := []string{"R", "B", "W"}
	if len(got) != len(want) {
		t.Fatalf("got %#v want %#v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("idx %d got %q want %q", i, got[i], want[i])
		}
	}
}

func TestNormalizeAgentScopes_Empty(t *testing.T) {
	if got := NormalizeAgentScopes(nil); len(got) != 0 {
		t.Fatalf("nil: got %#v", got)
	}
	if got := NormalizeAgentScopes([]string{"T", "LIVE"}); len(got) != 0 {
		t.Fatalf("all forbidden: got %#v", got)
	}
}
