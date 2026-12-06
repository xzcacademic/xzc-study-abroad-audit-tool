package refund

import "testing"

func TestEstimateProration(t *testing.T) {
	est := EstimateProration(20000, []string{"M1"})
	if est.CompletedWeightPct != 15 || est.SuggestedRefundCNY != 17000 {
		t.Fatalf("unexpected proration: %+v", est)
	}
}

func TestEscalationProtocol(t *testing.T) {
	steps := EscalationProtocol()
	if len(steps) != 6 {
		t.Fatalf("expected 6 steps, got %d", len(steps))
	}
}
