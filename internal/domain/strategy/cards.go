package strategy

import (
	"fmt"
	"strings"
)

// CardGameRequest represents a request to evaluate a casino card game state.
type CardGameRequest struct {
	GameType       string   `json:"game_type"`        // "blackjack" or "baccarat"
	PlayerHand     []string `json:"player_hand"`      // e.g., ["10", "6"] or ["Ace", "8"]
	DealerUpCard   string   `json:"dealer_up_card"`   // e.g., "7" (for Blackjack)
	TrueCount      float64  `json:"true_count"`       // Card counting true count if applicable
	BaccaratBet    string   `json:"baccarat_bet"`     // "player", "banker", "tie" (for Baccarat)
}

// CardGameAnalysis represents optimal mathematical recommendations and house edge.
type CardGameAnalysis struct {
	RecommendedAction string  `json:"recommended_action"` // "Hit", "Stand", "Double", "Split", "Banker", "Player", "Tie"
	ExpectedReturn    float64 `json:"expected_return"`    // EV per unit
	HouseEdge         float64 `json:"house_edge"`         // House edge percentage
	Explanation       string  `json:"explanation"`
}

// AnalyzeCardGame evaluates the mathematical optimal decision for Blackjack or Baccarat.
func AnalyzeCardGame(req CardGameRequest) (*CardGameAnalysis, error) {
	game := strings.ToLower(req.GameType)

	switch game {
	case "blackjack":
		return evaluateBlackjack(req)
	case "baccarat":
		return evaluateBaccarat(req)
	default:
		return nil, fmt.Errorf("unsupported card game type: %s (supported: 'blackjack', 'baccarat')", req.GameType)
	}
}

func evaluateBlackjack(req CardGameRequest) (*CardGameAnalysis, error) {
	if len(req.PlayerHand) == 0 {
		return nil, fmt.Errorf("player_hand cannot be empty for blackjack")
	}

	score, isSoft, isPair := calculateBlackjackScore(req.PlayerHand)

	action := "Hit"
	explanation := "Standard basic strategy recommendation based on current hand total and dealer upcard."
	houseEdge := 0.005 // Default ~0.5% house edge for standard rules

	dealerValue := parseCardValue(req.DealerUpCard)

	if isPair && len(req.PlayerHand) == 2 {
		if req.PlayerHand[0] == "A" || req.PlayerHand[0] == "8" {
			action = "Split"
			explanation = "Always split Aces and 8s according to basic strategy."
		}
	}

	if action != "Split" {
		if isSoft {
			if score >= 19 {
				action = "Stand"
			} else if score == 18 {
				if dealerValue >= 9 {
					action = "Hit"
				} else {
					action = "Stand"
				}
			} else {
				action = "Hit"
			}
		} else {
			if score >= 17 {
				action = "Stand"
			} else if score >= 13 && score <= 16 {
				if dealerValue >= 2 && dealerValue <= 6 {
					action = "Stand"
				} else {
					action = "Hit"
				}
			} else if score == 12 {
				if dealerValue >= 4 && dealerValue <= 6 {
					action = "Stand"
				} else {
					action = "Hit"
				}
			} else if score == 11 {
				action = "Double"
			} else {
				action = "Hit"
			}
		}
	}

	// Adjust EV estimation slightly based on True Count
	ev := -houseEdge + (req.TrueCount * 0.005)

	return &CardGameAnalysis{
		RecommendedAction: action,
		ExpectedReturn:    ev,
		HouseEdge:         houseEdge,
		Explanation:       explanation,
	}, nil
}

func evaluateBaccarat(req CardGameRequest) (*CardGameAnalysis, error) {
	bet := strings.ToLower(req.BaccaratBet)
	if bet == "" {
		bet = "banker"
	}

	var action string
	var houseEdge float64
	var explanation string

	switch bet {
	case "banker":
		action = "Banker"
		houseEdge = 0.0106 // 1.06% house edge
		explanation = "Betting on Banker has the lowest house edge (1.06%) in Baccarat, even after 5% commission."
	case "player":
		action = "Player"
		houseEdge = 0.0124 // 1.24% house edge
		explanation = "Betting on Player has a low house edge (1.24%) with no commission."
	case "tie":
		action = "Banker" // Recommend switching to Banker!
		houseEdge = 0.1436 // 14.36% house edge
		explanation = "Tie bet carries a severe house edge (~14.36%). Mathematically optimal decision is to avoid Tie and bet Banker."
	default:
		action = "Banker"
		houseEdge = 0.0106
		explanation = "Banker is the statistically optimal wager."
	}

	return &CardGameAnalysis{
		RecommendedAction: action,
		ExpectedReturn:    -houseEdge,
		HouseEdge:         houseEdge,
		Explanation:       explanation,
	}, nil
}

func calculateBlackjackScore(cards []string) (int, bool, bool) {
	total := 0
	aces := 0
	isPair := false

	if len(cards) == 2 && parseCardValue(cards[0]) == parseCardValue(cards[1]) {
		isPair = true
	}

	for _, c := range cards {
		val := parseCardValue(c)
		if val == 11 {
			aces++
		}
		total += val
	}

	isSoft := false
	for total > 21 && aces > 0 {
		total -= 10
		aces--
	}
	if aces > 0 && total <= 21 {
		isSoft = true
	}

	return total, isSoft, isPair
}

func parseCardValue(card string) int {
	card = strings.TrimSpace(strings.ToUpper(card))
	switch card {
	case "A", "ACE":
		return 11
	case "K", "KING", "Q", "QUEEN", "J", "JACK", "10":
		return 10
	case "9":
		return 9
	case "8":
		return 8
	case "7":
		return 7
	case "6":
		return 6
	case "5":
		return 5
	case "4":
		return 4
	case "3":
		return 3
	case "2":
		return 2
	default:
		return 10
	}
}
