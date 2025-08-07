package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/scibo-demo/backend/ent/bet"
	"github.com/scibo-demo/backend/ent/player"
	"github.com/scibo-demo/backend/internal/services"
)

// GameHandler handles game-related HTTP requests
type GameHandler struct {
	gameService *services.GameService
}

// NewGameHandler creates a new game handler instance
func NewGameHandler(gameService *services.GameService) *GameHandler {
	return &GameHandler{
		gameService: gameService,
	}
}

// NewGameRequest represents the request to create a new game
type NewGameRequest struct {
	PlayerUsername string `json:"player_username" binding:"required"`
}

// NewGameResponse represents the response for a new game
type NewGameResponse struct {
	GameID   string `json:"game_id"`
	PlayerID string `json:"player_id"`
	Status   string `json:"status"`
	Balance  float64 `json:"balance"`
}

// PlaceBetRequest represents the request to place a bet
type PlaceBetRequest struct {
	GameID      string  `json:"game_id" binding:"required"`
	BetTypeCode string  `json:"bet_type_code" binding:"required"`
	BetValue    string  `json:"bet_value" binding:"required"`
	Amount      float64 `json:"amount" binding:"required,min=10,max=10000"`
}

// PlaceBetResponse represents the response for placing a bet
type PlaceBetResponse struct {
	BetID    string  `json:"bet_id"`
	GameID   string  `json:"game_id"`
	BetType  string  `json:"bet_type"`
	Amount   float64 `json:"amount"`
	Odds     float64 `json:"odds"`
}

// RollDiceRequest represents the request to roll dice
type RollDiceRequest struct {
	GameID string `json:"game_id" binding:"required"`
}

// RollDiceResponse represents the response for rolling dice
type RollDiceResponse struct {
	Dice1      int     `json:"dice1"`
	Dice2      int     `json:"dice2"`
	Dice3      int     `json:"dice3"`
	Total      int     `json:"total"`
	Wins       []WinDetail `json:"wins"`
	TotalPayout float64 `json:"total_payout"`
}

// WinDetail represents details of a winning bet
type WinDetail struct {
	BetID   string  `json:"bet_id"`
	BetType string  `json:"bet_type"`
	Amount  float64 `json:"amount"`
	Payout  float64 `json:"payout"`
}

// GameHistoryResponse represents a game in history
type GameHistoryResponse struct {
	GameID     string    `json:"game_id"`
	Status     string    `json:"status"`
	TotalBet   float64   `json:"total_bet"`
	TotalPayout float64  `json:"total_payout"`
	CreatedAt  string    `json:"created_at"`
	Bets       []BetDetail `json:"bets"`
}

// BetDetail represents details of a bet in history
type BetDetail struct {
	BetType  string  `json:"bet_type"`
	BetValue string  `json:"bet_value"`
	Amount   float64 `json:"amount"`
	Payout   float64 `json:"payout"`
	IsWin    bool    `json:"is_win"`
}

// NewGame creates a new game session
func (h *GameHandler) NewGame(c *gin.Context) {
	var req NewGameRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Get or create player
	player, err := h.gameService.GetOrCreatePlayer(c.Request.Context(), req.PlayerUsername)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get or create player"})
		return
	}

	// Create new game session
	gameSession, err := h.gameService.CreateNewGame(c.Request.Context(), player.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create game session"})
		return
	}

	c.JSON(http.StatusOK, NewGameResponse{
		GameID:   gameSession.ID.String(),
		PlayerID: player.ID.String(),
		Status:   string(gameSession.Status),
		Balance:  player.Balance,
	})
}

// PlaceBet places a bet on a game
func (h *GameHandler) PlaceBet(c *gin.Context) {
	var req PlaceBetRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Parse game ID
	gameID, err := uuid.Parse(req.GameID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid game ID"})
		return
	}

	// Place bet
	bet, err := h.gameService.PlaceBet(c.Request.Context(), gameID, req.BetTypeCode, req.BetValue, req.Amount)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, PlaceBetResponse{
		BetID:    bet.ID.String(),
		GameID:   bet.GameSessionID.String(),
		BetType:  req.BetTypeCode,
		Amount:   bet.Amount,
		Odds:     bet.Odds,
	})
}

// RollDice rolls the dice for a game
func (h *GameHandler) RollDice(c *gin.Context) {
	var req RollDiceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Parse game ID
	gameID, err := uuid.Parse(req.GameID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid game ID"})
		return
	}

	// Roll dice
	roll, err := h.gameService.RollDice(c.Request.Context(), gameID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Get game session with bets to calculate wins
	gameSession, err := h.gameService.Client.GameSession.
		Get(c.Request.Context(), gameID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get game session"})
		return
	}

	// Get winning bets
	bets, err := h.gameService.Client.Bet.
		Query().
		Where(bet.GameSessionID(gameID)).
		Where(bet.IsWinEQ(true)).
		WithBetType().
		All(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get bets"})
		return
	}

	wins := make([]WinDetail, 0)
	for _, b := range bets {
		if b.Edges.BetType != nil {
			wins = append(wins, WinDetail{
				BetID:   b.ID.String(),
				BetType: b.Edges.BetType.Name,
				Amount:  b.Amount,
				Payout:  b.Payout,
			})
		}
	}

	c.JSON(http.StatusOK, RollDiceResponse{
		Dice1:       roll.Dice1,
		Dice2:       roll.Dice2,
		Dice3:       roll.Dice3,
		Total:       roll.Total,
		Wins:        wins,
		TotalPayout: gameSession.TotalPayout,
	})
}

// GetGameHistory gets the game history for a player
func (h *GameHandler) GetGameHistory(c *gin.Context) {
	// Get player username from query
	username := c.Query("username")
	if username == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Username is required"})
		return
	}

	// Get limit from query (default 10)
	limitStr := c.DefaultQuery("limit", "10")
	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit < 1 || limit > 100 {
		limit = 10
	}

	// Get player
	player, err := h.gameService.Client.Player.
		Query().
		Where(player.Username(username)).
		Only(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Player not found"})
		return
	}

	// Get game history
	games, err := h.gameService.GetGameHistory(c.Request.Context(), player.ID, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get game history"})
		return
	}

	// Format response
	history := make([]GameHistoryResponse, 0)
	for _, g := range games {
		gameResp := GameHistoryResponse{
			GameID:      g.ID.String(),
			Status:      string(g.Status),
			TotalBet:    g.TotalBetAmount,
			TotalPayout: g.TotalPayout,
			CreatedAt:   g.CreatedAt.Format("2006-01-02 15:04:05"),
			Bets:        make([]BetDetail, 0),
		}

		// Add bet details
		for _, b := range g.Edges.Bets {
			betTypeName := ""
			if b.Edges.BetType != nil {
				betTypeName = b.Edges.BetType.Name
			}
			
			gameResp.Bets = append(gameResp.Bets, BetDetail{
				BetType:  betTypeName,
				BetValue: b.BetValue,
				Amount:   b.Amount,
				Payout:   b.Payout,
				IsWin:    b.IsWin != nil && *b.IsWin,
			})
		}

		history = append(history, gameResp)
	}

	c.JSON(http.StatusOK, gin.H{
		"history": history,
		"count":   len(history),
	})
}

// ResetRoundRequest represents the request to reset a game round
type ResetRoundRequest struct {
	GameID string `json:"game_id" binding:"required"`
}

// ResetRound resets a finished game session to accept new bets
func (h *GameHandler) ResetRound(c *gin.Context) {
	var req ResetRoundRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid request format: " + err.Error(),
		})
		return
	}

	// Parse game session ID
	gameSessionID, err := uuid.Parse(req.GameID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid game ID format",
		})
		return
	}

	// Reset the game round
	gameSession, err := h.gameService.ResetGameRound(c.Request.Context(), gameSessionID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"game_id": gameSession.ID.String(),
		"status":  gameSession.Status,
		"message": "Game round reset successfully",
	})
}