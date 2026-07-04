package strategy

import (
	"testing"
)

func TestAnalyzeCardGame_Blackjack(t *testing.T) {
	req := CardGameRequest{
		GameType:     "blackjack",
		PlayerHand:   []string{"A", "A"},
		DealerUpCard: "10",
	}

	analysis, err := AnalyzeCardGame(req)
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}

	if analysis.RecommendedAction != "Split" {
		t.Errorf("expected recommendation 'Split' for pair of Aces, got: %s", analysis.RecommendedAction)
	}
}

func TestAnalyzeCardGame_Baccarat(t *testing.T) {
	req := CardGameRequest{
		GameType:    "baccarat",
		BaccaratBet: "tie",
	}

	analysis, err := AnalyzeCardGame(req)
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}

	if analysis.HouseEdge <= 0.10 {
		t.Errorf("expected house edge for Tie > 10%%, got: %f", analysis.HouseEdge)
	}
}
