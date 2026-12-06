package audit

import "testing"

func TestEvaluateAllPassed(t *testing.T) {
	all := []string{"C1", "C2", "C3", "C4", "C5", "C6", "C7", "C8", "C9", "C10"}
	res := Evaluate(all)
	if res.Score != 100 || res.MaxScore != 100 {
		t.Fatalf("expected 100/100, got %d/%d", res.Score, res.MaxScore)
	}
	if res.RiskLevel != "LOW_RISK" {
		t.Fatalf("expected LOW_RISK, got %s", res.RiskLevel)
	}
	if len(res.MissingClauses) != 0 {
		t.Fatalf("expected 0 missing clauses, got %d", len(res.MissingClauses))
	}
}

func TestEvaluateCriticalMissing(t *testing.T) {
	res := Evaluate([]string{"C1", "C4", "C8"})
	if res.RiskLevel != "HIGH_RISK" {
		t.Fatalf("expected HIGH_RISK, got %s", res.RiskLevel)
	}
	if res.CriticalMissing == 0 {
		t.Fatalf("expected critical missing clauses > 0")
	}
}

func TestFeeBenchmarks(t *testing.T) {
	b := FeeBenchmarks()
	if len(b) != 6 {
		t.Fatalf("expected 6 destination benchmarks, got %d", len(b))
	}
}
