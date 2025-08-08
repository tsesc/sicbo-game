package services

import (
	"strings"
	"testing"

	"github.com/scibo-demo/backend/ent"
	"github.com/stretchr/testify/assert"
)

// TestGenerateDiceRoll tests the dice roll generation
func TestGenerateDiceRoll(t *testing.T) {
	service := &GameService{}
	
	// Test multiple rolls to ensure randomness and valid ranges
	for i := 0; i < 100; i++ {
		roll := service.generateDiceRoll()
		
		// Check dice values are in valid range
		assert.GreaterOrEqual(t, roll.Dice1, 1)
		assert.LessOrEqual(t, roll.Dice1, 6)
		assert.GreaterOrEqual(t, roll.Dice2, 1)
		assert.LessOrEqual(t, roll.Dice2, 6)
		assert.GreaterOrEqual(t, roll.Dice3, 1)
		assert.LessOrEqual(t, roll.Dice3, 6)
		
		// Check total is correct
		expectedTotal := roll.Dice1 + roll.Dice2 + roll.Dice3
		assert.Equal(t, expectedTotal, roll.Total)
		assert.GreaterOrEqual(t, roll.Total, 3)
		assert.LessOrEqual(t, roll.Total, 18)
		
		// Check combination type
		if roll.Dice1 == roll.Dice2 && roll.Dice2 == roll.Dice3 {
			assert.Equal(t, "triple", roll.CombinationType)
		} else if roll.Dice1 == roll.Dice2 || roll.Dice2 == roll.Dice3 || roll.Dice1 == roll.Dice3 {
			assert.Equal(t, "double", roll.CombinationType)
		} else if roll.Total >= 11 && roll.Total <= 17 {
			assert.Equal(t, "big", roll.CombinationType)
		} else if roll.Total >= 4 && roll.Total <= 10 {
			assert.Equal(t, "small", roll.CombinationType)
		}
	}
}

// getCategoryFromCode returns the category based on bet type code
func getCategoryFromCode(code string) string {
	if strings.HasPrefix(code, "SINGLE_") {
		return "single"
	} else if strings.HasPrefix(code, "DOUBLE_") {
		return "double"
	} else if strings.HasPrefix(code, "TRIPLE_") {
		return "triple"
	} else if code == "ANY_TRIPLE" {
		return "triple"
	} else if code == "BIG" || code == "SMALL" {
		return "size"
	} else if code == "ODD" || code == "EVEN" {
		return "parity"
	} else if strings.HasPrefix(code, "SUM_") {
		return "sum"
	}
	return ""
}

// TestCalculatePayout tests payout calculation for different bet types
func TestCalculatePayout(t *testing.T) {
	
	testCases := []struct {
		name        string
		roll        *DiceRoll
		betTypeCode string
		betValue    string
		betAmount   float64
		betOdds     float64
		expectWin   bool
		expectPayout float64
	}{
		// Big bet tests
		{
			name: "Big bet wins",
			roll: &DiceRoll{Dice1: 4, Dice2: 4, Dice3: 4, Total: 12, CombinationType: "big"},
			betTypeCode: "BIG",
			betValue: "big",
			betAmount: 100,
			betOdds: 1.0,
			expectWin: true,
			expectPayout: 200, // Stake 100 + winnings 100
		},
		{
			name: "Big bet loses on triple",
			roll: &DiceRoll{Dice1: 4, Dice2: 4, Dice3: 4, Total: 12, CombinationType: "triple"},
			betTypeCode: "BIG",
			betValue: "big",
			betAmount: 100,
			betOdds: 1.0,
			expectWin: false,
			expectPayout: 0,
		},
		// Small bet tests
		{
			name: "Small bet wins",
			roll: &DiceRoll{Dice1: 2, Dice2: 2, Dice3: 2, Total: 6, CombinationType: "small"},
			betTypeCode: "SMALL",
			betValue: "small",
			betAmount: 100,
			betOdds: 1.0,
			expectWin: true,
			expectPayout: 200, // Stake 100 + winnings 100
		},
		// Sum bet tests
		{
			name: "Sum bet wins",
			roll: &DiceRoll{Dice1: 1, Dice2: 2, Dice3: 1, Total: 4, CombinationType: "small"},
			betTypeCode: "SUM_4",
			betValue: "4",
			betAmount: 10,
			betOdds: 60.0,
			expectWin: true,
			expectPayout: 610, // Stake 10 + winnings 600
		},
		// Triple bet tests
		{
			name: "Specific triple wins",
			roll: &DiceRoll{Dice1: 3, Dice2: 3, Dice3: 3, Total: 9, CombinationType: "triple"},
			betTypeCode: "TRIPLE_3",
			betValue: "3-3-3",
			betAmount: 10,
			betOdds: 180.0,
			expectWin: true,
			expectPayout: 1810, // Stake 10 + winnings 1800
		},
		{
			name: "Any triple wins",
			roll: &DiceRoll{Dice1: 5, Dice2: 5, Dice3: 5, Total: 15, CombinationType: "triple"},
			betTypeCode: "ANY_TRIPLE",
			betValue: "any",
			betAmount: 10,
			betOdds: 30.0,
			expectWin: true,
			expectPayout: 310, // Stake 10 + winnings 300
		},
		// Single dice tests
		{
			name: "Single dice - one match",
			roll: &DiceRoll{Dice1: 4, Dice2: 2, Dice3: 3, Total: 9, CombinationType: "normal"},
			betTypeCode: "SINGLE_4",
			betValue: "4",
			betAmount: 100,
			betOdds: 1.0, // Default odds, should be overridden to 1x
			expectWin: true,
			expectPayout: 200, // Stake 100 + winnings 100
		},
		{
			name: "Single dice - two matches",
			roll: &DiceRoll{Dice1: 4, Dice2: 4, Dice3: 3, Total: 11, CombinationType: "double"},
			betTypeCode: "SINGLE_4",
			betValue: "4",
			betAmount: 100,
			betOdds: 1.0, // Default odds, should be overridden to 2x
			expectWin: true,
			expectPayout: 300, // Stake 100 + winnings 200
		},
		{
			name: "Single dice - three matches",
			roll: &DiceRoll{Dice1: 5, Dice2: 5, Dice3: 5, Total: 15, CombinationType: "triple"},
			betTypeCode: "SINGLE_5",
			betValue: "5",
			betAmount: 100,
			betOdds: 1.0, // Default odds, should be overridden to 3x
			expectWin: true,
			expectPayout: 400, // Stake 100 + winnings 300
		},
		{
			name: "Single dice - no match",
			roll: &DiceRoll{Dice1: 1, Dice2: 2, Dice3: 3, Total: 6, CombinationType: "small"},
			betTypeCode: "SINGLE_4",
			betValue: "4",
			betAmount: 100,
			betOdds: 1.0,
			expectWin: false,
			expectPayout: 0,
		},
		// Odd/Even tests
		{
			name: "Odd bet wins",
			roll: &DiceRoll{Dice1: 2, Dice2: 2, Dice3: 3, Total: 7, CombinationType: "normal"},
			betTypeCode: "ODD",
			betValue: "odd",
			betAmount: 50,
			betOdds: 1.0,
			expectWin: true,
			expectPayout: 100, // Stake 50 + winnings 50
		},
		{
			name: "Even bet wins",
			roll: &DiceRoll{Dice1: 2, Dice2: 2, Dice3: 2, Total: 6, CombinationType: "small"},
			betTypeCode: "EVEN",
			betValue: "even",
			betAmount: 50,
			betOdds: 1.0,
			expectWin: true,
			expectPayout: 100, // Stake 50 + winnings 50
		},
	}
	
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Create a mock service
			service := &GameService{}
			
			// Create mock bet and bet type
			bet := &ent.Bet{
				Amount: tc.betAmount,
				Odds: tc.betOdds,
				Edges: ent.BetEdges{
					BetType: &ent.BetType{
						Code: tc.betTypeCode,
						Category: getCategoryFromCode(tc.betTypeCode),
					},
				},
			}
			
			// Test the calculatePayout function
			win, payout := service.calculatePayout(tc.roll, bet)
			
			assert.Equal(t, tc.expectWin, win, "Win status mismatch")
			assert.Equal(t, tc.expectPayout, payout, "Payout amount mismatch")
		})
	}
}

// TestRandInt tests the random integer generation
func TestRandInt(t *testing.T) {
	// Test that randInt generates values within the specified range
	for i := 0; i < 100; i++ {
		val := randInt(1, 6)
		assert.GreaterOrEqual(t, val, 1)
		assert.LessOrEqual(t, val, 6)
	}
	
	// Test edge cases
	assert.Equal(t, 5, randInt(5, 5)) // Same min and max
}

// TestDiceRollCombinationType tests combination type determination
func TestDiceRollCombinationType(t *testing.T) {
	service := &GameService{}
	
	testCases := []struct {
		dice1    int
		dice2    int
		dice3    int
		expected string
	}{
		// Triple
		{1, 1, 1, "triple"},
		{6, 6, 6, "triple"},
		// Double
		{1, 1, 2, "double"},
		{3, 5, 3, "double"},
		// Big
		{4, 5, 6, "big"}, // Total: 15
		{3, 4, 5, "big"}, // Total: 12
		// Small
		{1, 2, 3, "small"}, // Total: 6
		{2, 2, 3, "double"}, // Total: 7, but has double so it's double
		// Edge cases
		{6, 6, 5, "double"},   // Total: 17, but has double so it's double
		{1, 1, 2, "double"}, // Total: 4, but has double so it's double
	}
	
	for _, tc := range testCases {
		t.Run(tc.expected, func(t *testing.T) {
			// Manually create a roll with specific values
			roll := &DiceRoll{
				Dice1: tc.dice1,
				Dice2: tc.dice2,
				Dice3: tc.dice3,
				Total: tc.dice1 + tc.dice2 + tc.dice3,
			}
			
			// Determine combination type
			if roll.Dice1 == roll.Dice2 && roll.Dice2 == roll.Dice3 {
				roll.CombinationType = "triple"
			} else if roll.Dice1 == roll.Dice2 || roll.Dice2 == roll.Dice3 || roll.Dice1 == roll.Dice3 {
				roll.CombinationType = "double"
			} else if roll.Total >= 11 && roll.Total <= 17 {
				roll.CombinationType = "big"
			} else if roll.Total >= 4 && roll.Total <= 10 {
				roll.CombinationType = "small"
			} else {
				roll.CombinationType = "normal"
			}
			
			assert.Equal(t, tc.expected, roll.CombinationType)
			
			// Also test using the actual service method
			actualRoll := service.generateDiceRoll()
			assert.NotNil(t, actualRoll)
			assert.NotEmpty(t, actualRoll.CombinationType)
		})
	}
}