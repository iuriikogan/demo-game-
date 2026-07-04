package odds

import (
	"fmt"
	"math"
)

// SportsBetRequest represents a request to analyze a sports wager.
type SportsBetRequest struct {
	Sport         string  `json:"sport"`
	MatchName     string  `json:"match_name"`
	BetType       string  `json:"bet_type"`       // e.g., "1X2", "Asian Handicap", "Over/Under"
	DecimalOdds   float64 `json:"decimal_odds"`   // Offered odds (e.g., 2.10)
	EstimatedProb float64 `json:"estimated_prob"` // Estimated win probability (0.0 to 1.0)
	StakeAmount   float64 `json:"stake_amount"`   // Bet size in local currency (RON)
}

// SportsBetAnalysis represents the mathematical evaluation of a sports wager.
type SportsBetAnalysis struct {
	ImpliedProbability float64 `json:"implied_probability"` // Probability derived from odds
	ExpectedValue      float64 `json:"expected_value"`      // EV per unit bet
	KellyFraction      float64 `json:"kelly_fraction"`      // Recommended fraction of bankroll
	TotalPotentialPayout float64 `json:"total_potential_payout"`
	RiskRating         string  `json:"risk_rating"`         // Low, Medium, High, Extreme
	IsValueBet         bool    `json:"is_value_bet"`
}

// CalculateSportsOdds performs mathematical analysis on decimal odds and estimated probabilities.
func CalculateSportsOdds(req SportsBetRequest) (*SportsBetAnalysis, error) {
	if req.DecimalOdds <= 1.0 {
		return nil, fmt.Errorf("invalid decimal odds %f: must be greater than 1.0", req.DecimalOdds)
	}
	if req.EstimatedProb < 0.0 || req.EstimatedProb > 1.0 {
		return nil, fmt.Errorf("invalid estimated probability %f: must be between 0.0 and 1.0", req.EstimatedProb)
	}

	impliedProb := 1.0 / req.DecimalOdds
	ev := (req.EstimatedProb * (req.DecimalOdds - 1.0)) - (1.0 - req.EstimatedProb)

	// Kelly Criterion formula: f* = (b*p - q) / b where b = decimal_odds - 1, p = prob, q = 1 - p
	b := req.DecimalOdds - 1.0
	p := req.EstimatedProb
	q := 1.0 - p
	kellyFraction := 0.0
	if b > 0 {
		kellyFraction = (b*p - q) / b
		if kellyFraction < 0 {
			kellyFraction = 0
		}
	}

	potentialPayout := req.StakeAmount * req.DecimalOdds

	riskRating := "Low"
	switch {
	case req.DecimalOdds > 5.0:
		riskRating = "Extreme"
	case req.DecimalOdds > 3.0:
		riskRating = "High"
	case req.DecimalOdds > 2.0:
		riskRating = "Medium"
	}

	return &SportsBetAnalysis{
		ImpliedProbability:   math.Round(impliedProb*10000) / 10000,
		ExpectedValue:        math.Round(ev*10000) / 10000,
		KellyFraction:        math.Round(kellyFraction*10000) / 10000,
		TotalPotentialPayout: math.Round(potentialPayout*100) / 100,
		RiskRating:           riskRating,
		IsValueBet:           ev > 0.0,
	}, nil
}
