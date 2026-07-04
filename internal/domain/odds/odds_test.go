package odds

import (
	"testing"
)

func TestCalculateSportsOdds(t *testing.T) {
	req := SportsBetRequest{
		Sport:         "Football",
		MatchName:     "FCSB vs CFR Cluj",
		BetType:       "1X2",
		DecimalOdds:   2.00,
		EstimatedProb: 0.60,
		StakeAmount:   100.0,
	}

	analysis, err := CalculateSportsOdds(req)
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}

	if !analysis.IsValueBet {
		t.Errorf("expected value bet to be true, got false")
	}

	if analysis.ExpectedValue <= 0 {
		t.Errorf("expected EV > 0, got %f", analysis.ExpectedValue)
	}

	if analysis.ImpliedProbability != 0.5 {
		t.Errorf("expected implied prob 0.5, got %f", analysis.ImpliedProbability)
	}
}
