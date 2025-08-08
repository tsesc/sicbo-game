package services

import (
	"context"
	"crypto/rand"
	"fmt"
	"math/big"
	"strconv"
	"strings"

	"github.com/google/uuid"
	"github.com/scibo-demo/backend/ent"
	"github.com/scibo-demo/backend/ent/bet"
	"github.com/scibo-demo/backend/ent/bettype"
	"github.com/scibo-demo/backend/ent/gamesession"
	"github.com/scibo-demo/backend/ent/player"
)

// GameService handles all game-related business logic
type GameService struct {
	Client *ent.Client // Exposed for handler access
}

// NewGameService creates a new game service instance
func NewGameService(client *ent.Client) *GameService {
	return &GameService{
		Client: client,
	}
}

// DiceRoll represents the result of rolling three dice
type DiceRoll struct {
	Dice1           int
	Dice2           int
	Dice3           int
	Total           int
	CombinationType string
}

// CreateNewGame creates a new game session for a player
func (s *GameService) CreateNewGame(ctx context.Context, playerID uuid.UUID) (*ent.GameSession, error) {
	// Check if player exists
	p, err := s.Client.Player.Get(ctx, playerID)
	if err != nil {
		return nil, fmt.Errorf("player not found: %w", err)
	}

	// Check if player has active status
	if p.Status != "active" {
		return nil, fmt.Errorf("player is not active")
	}

	// Create new game session
	gameSession, err := s.Client.GameSession.
		Create().
		SetPlayerID(playerID).
		SetStatus("betting").
		Save(ctx)
	
	if err != nil {
		return nil, fmt.Errorf("failed to create game session: %w", err)
	}

	return gameSession, nil
}

// PlaceBet places a bet for a game session
func (s *GameService) PlaceBet(ctx context.Context, gameSessionID uuid.UUID, betTypeCode string, betValue string, amount float64) (*ent.Bet, error) {
	// Validate amount
	if amount < 10 || amount > 10000 {
		return nil, fmt.Errorf("bet amount must be between 10 and 10000")
	}

	// Get game session
	gs, err := s.Client.GameSession.Get(ctx, gameSessionID)
	if err != nil {
		return nil, fmt.Errorf("game session not found: %w", err)
	}

	// Check if game session is in betting status
	if gs.Status != "betting" {
		return nil, fmt.Errorf("game session is not accepting bets")
	}

	// Get bet type
	bt, err := s.Client.BetType.
		Query().
		Where(bettype.Code(betTypeCode)).
		Only(ctx)
	if err != nil {
		return nil, fmt.Errorf("bet type not found: %w", err)
	}

	// Get player and check balance
	p, err := s.Client.Player.Get(ctx, gs.PlayerID)
	if err != nil {
		return nil, fmt.Errorf("player not found: %w", err)
	}

	if p.Balance < amount {
		return nil, fmt.Errorf("insufficient balance")
	}

	// Start transaction
	tx, err := s.Client.Tx(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to start transaction: %w", err)
	}
	defer tx.Rollback()

	// Create bet
	newBet, err := tx.Bet.
		Create().
		SetGameSessionID(gameSessionID).
		SetBetTypeID(bt.ID).
		SetBetValue(betValue).
		SetAmount(amount).
		SetOdds(bt.MaxOdds). // Use max odds for simplicity
		Save(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to create bet: %w", err)
	}

	// Update player balance
	_, err = tx.Player.
		UpdateOneID(p.ID).
		SetBalance(p.Balance - amount).
		Save(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to update player balance: %w", err)
	}

	// Update game session total bet amount
	_, err = tx.GameSession.
		UpdateOneID(gameSessionID).
		SetTotalBetAmount(gs.TotalBetAmount + amount).
		Save(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to update game session: %w", err)
	}

	// Create transaction record
	_, err = tx.Transaction.
		Create().
		SetPlayerID(p.ID).
		SetGameSessionID(gameSessionID).
		SetTransactionType("bet").
		SetAmount(amount).
		SetBalanceBefore(p.Balance).
		SetBalanceAfter(p.Balance - amount).
		SetNillableDescription(strPtr(fmt.Sprintf("Bet on %s", betTypeCode))).
		Save(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to create transaction: %w", err)
	}

	// Commit transaction
	if err = tx.Commit(); err != nil {
		return nil, fmt.Errorf("failed to commit transaction: %w", err)
	}

	return newBet, nil
}

// RollDice rolls the dice and determines winners
func (s *GameService) RollDice(ctx context.Context, gameSessionID uuid.UUID) (*DiceRoll, error) {
	// Get game session
	gs, err := s.Client.GameSession.Get(ctx, gameSessionID)
	if err != nil {
		return nil, fmt.Errorf("game session not found: %w", err)
	}

	// Check if game session is in betting status
	if gs.Status != "betting" {
		return nil, fmt.Errorf("game session is not ready for rolling")
	}

	// Generate random dice values
	roll := s.generateDiceRoll()

	// Start transaction
	tx, err := s.Client.Tx(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to start transaction: %w", err)
	}
	defer tx.Rollback()

	// Update game session status
	_, err = tx.GameSession.
		UpdateOneID(gameSessionID).
		SetStatus("rolling").
		Save(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to update game session status: %w", err)
	}

	// Create dice result
	_, err = tx.DiceResult.
		Create().
		SetGameSessionID(gameSessionID).
		SetDice1(roll.Dice1).
		SetDice2(roll.Dice2).
		SetDice3(roll.Dice3).
		SetTotal(roll.Total).
		SetCombinationType(roll.CombinationType).
		Save(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to create dice result: %w", err)
	}

	// Get all bets for this game session
	bets, err := tx.Bet.
		Query().
		Where(bet.GameSessionID(gameSessionID)).
		WithBetType().
		All(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get bets: %w", err)
	}

	// Calculate payouts
	totalPayout := 0.0
	for _, b := range bets {
		isWin, payout := s.calculatePayout(roll, b)
		
		// Update bet with result
		_, err = tx.Bet.
			UpdateOneID(b.ID).
			SetIsWin(isWin).
			SetPayout(payout).
			Save(ctx)
		if err != nil {
			return nil, fmt.Errorf("failed to update bet: %w", err)
		}

		totalPayout += payout
	}

	// Update player balance if there's payout
	if totalPayout > 0 {
		p, err := tx.Player.Get(ctx, gs.PlayerID)
		if err != nil {
			return nil, fmt.Errorf("failed to get player: %w", err)
		}

		_, err = tx.Player.
			UpdateOneID(p.ID).
			SetBalance(p.Balance + totalPayout).
			Save(ctx)
		if err != nil {
			return nil, fmt.Errorf("failed to update player balance: %w", err)
		}

		// Create payout transaction
		_, err = tx.Transaction.
			Create().
			SetPlayerID(p.ID).
			SetGameSessionID(gameSessionID).
			SetTransactionType("payout").
			SetAmount(totalPayout).
			SetBalanceBefore(p.Balance).
			SetBalanceAfter(p.Balance + totalPayout).
			SetNillableDescription(strPtr("Game payout")).
			Save(ctx)
		if err != nil {
			return nil, fmt.Errorf("failed to create payout transaction: %w", err)
		}
	}

	// Update game session to finished
	_, err = tx.GameSession.
		UpdateOneID(gameSessionID).
		SetStatus("finished").
		SetTotalPayout(totalPayout).
		Save(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to finalize game session: %w", err)
	}

	// Commit transaction
	if err = tx.Commit(); err != nil {
		return nil, fmt.Errorf("failed to commit transaction: %w", err)
	}

	return roll, nil
}

// GetGameHistory gets the game history for a player
func (s *GameService) GetGameHistory(ctx context.Context, playerID uuid.UUID, limit int) ([]*ent.GameSession, error) {
	return s.Client.GameSession.
		Query().
		Where(gamesession.PlayerID(playerID)).
		Order(ent.Desc(gamesession.FieldCreatedAt)).
		Limit(limit).
		WithBets(func(bq *ent.BetQuery) {
			bq.WithBetType()
		}).
		All(ctx)
}

// generateDiceRoll generates a random dice roll
func (s *GameService) generateDiceRoll() *DiceRoll {
	dice1 := randInt(1, 6)
	dice2 := randInt(1, 6)
	dice3 := randInt(1, 6)
	total := dice1 + dice2 + dice3

	// Determine combination type
	var combType string
	if dice1 == dice2 && dice2 == dice3 {
		combType = "triple"
	} else if dice1 == dice2 || dice2 == dice3 || dice1 == dice3 {
		combType = "double"
	} else if total >= 11 && total <= 17 {
		combType = "big"
	} else if total >= 4 && total <= 10 {
		combType = "small"
	} else {
		combType = "normal"
	}

	return &DiceRoll{
		Dice1:           dice1,
		Dice2:           dice2,
		Dice3:           dice3,
		Total:           total,
		CombinationType: combType,
	}
}

// calculatePayout calculates if a bet wins and the payout amount
func (s *GameService) calculatePayout(roll *DiceRoll, b *ent.Bet) (bool, float64) {
	betType := b.Edges.BetType
	if betType == nil {
		return false, 0
	}

	isWin := false
	payoutMultiplier := b.Odds // Default to the bet type's odds
	
	switch betType.Category {
	case "size":
		if betType.Code == "BIG" && roll.Total >= 11 && roll.Total <= 17 && roll.CombinationType != "triple" {
			isWin = true
		} else if betType.Code == "SMALL" && roll.Total >= 4 && roll.Total <= 10 && roll.CombinationType != "triple" {
			isWin = true
		}
	
	case "parity":
		if betType.Code == "ODD" && roll.Total%2 == 1 {
			isWin = true
		} else if betType.Code == "EVEN" && roll.Total%2 == 0 {
			isWin = true
		}
	
	case "sum":
		sumValue, _ := strconv.Atoi(strings.TrimPrefix(betType.Code, "SUM_"))
		if roll.Total == sumValue {
			isWin = true
		}
	
	case "single":
		diceValue, _ := strconv.Atoi(strings.TrimPrefix(betType.Code, "SINGLE_"))
		count := 0
		if roll.Dice1 == diceValue {
			count++
		}
		if roll.Dice2 == diceValue {
			count++
		}
		if roll.Dice3 == diceValue {
			count++
		}
		if count > 0 {
			isWin = true
			// Single dice payouts: 1:1 for one match, 2:1 for two, 3:1 for three
			payoutMultiplier = float64(count)
		}
	
	case "double":
		diceValue, _ := strconv.Atoi(strings.TrimPrefix(betType.Code, "DOUBLE_"))
		count := 0
		if roll.Dice1 == diceValue {
			count++
		}
		if roll.Dice2 == diceValue {
			count++
		}
		if roll.Dice3 == diceValue {
			count++
		}
		if count >= 2 {
			isWin = true
		}
	
	case "triple":
		if betType.Code == "ANY_TRIPLE" && roll.CombinationType == "triple" {
			isWin = true
		} else if strings.HasPrefix(betType.Code, "TRIPLE_") {
			diceValue, _ := strconv.Atoi(strings.TrimPrefix(betType.Code, "TRIPLE_"))
			if roll.Dice1 == diceValue && roll.Dice2 == diceValue && roll.Dice3 == diceValue {
				isWin = true
			}
		}
	
	case "combination":
		// Parse combination like "1-2"
		parts := strings.Split(b.BetValue, "-")
		if len(parts) == 2 {
			val1, _ := strconv.Atoi(parts[0])
			val2, _ := strconv.Atoi(parts[1])
			
			diceValues := []int{roll.Dice1, roll.Dice2, roll.Dice3}
			hasVal1 := false
			hasVal2 := false
			
			for _, v := range diceValues {
				if v == val1 {
					hasVal1 = true
				}
				if v == val2 {
					hasVal2 = true
				}
			}
			
			if hasVal1 && hasVal2 {
				isWin = true
			}
		}
	}

	if isWin {
		// Return stake + winnings (stake * multiplier)
		return true, b.Amount + (b.Amount * payoutMultiplier)
	}
	return false, 0
}

// GetOrCreatePlayer gets an existing player or creates a new one
func (s *GameService) GetOrCreatePlayer(ctx context.Context, username string) (*ent.Player, error) {
	// Try to get existing player
	p, err := s.Client.Player.
		Query().
		Where(player.Username(username)).
		Only(ctx)
	
	if err != nil {
		if ent.IsNotFound(err) {
			// Create new player
			p, err = s.Client.Player.
				Create().
				SetUsername(username).
				Save(ctx)
			if err != nil {
				return nil, fmt.Errorf("failed to create player: %w", err)
			}
			return p, nil
		}
		return nil, fmt.Errorf("failed to query player: %w", err)
	}

	return p, nil
}

// ResetGameRound is deprecated - we now create new game sessions for each round
// Keeping this method for backward compatibility, but it's no longer used
func (s *GameService) ResetGameRound(ctx context.Context, gameSessionID uuid.UUID) (*ent.GameSession, error) {
	return nil, fmt.Errorf("game round reset is deprecated - please create a new game session instead")
}

// Helper functions

func randInt(min, max int) int {
	n, _ := rand.Int(rand.Reader, big.NewInt(int64(max-min+1)))
	return int(n.Int64()) + min
}

func strPtr(s string) *string {
	return &s
}