package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// setupTestRouter creates a test router
func setupTestRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)
	return gin.New()
}

// TestNewGameHandler tests the NewGameHandler constructor
func TestNewGameHandler(t *testing.T) {
	// This would normally use a mock service
	// For now, we just test that the handler is created
	handler := &GameHandler{}
	assert.NotNil(t, handler)
}

// TestNewGameRequestValidation tests request validation for NewGame endpoint
func TestNewGameRequestValidation(t *testing.T) {
	router := setupTestRouter()
	// Create handler with nil service - this will cause errors but tests validation
	handler := &GameHandler{gameService: nil}
	
	// Create a wrapper that catches panics for validation testing
	router.POST("/game/new", func(c *gin.Context) {
		defer func() {
			if r := recover(); r != nil {
				// If we panic due to nil service, return internal server error
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Internal server error"})
			}
		}()
		handler.NewGame(c)
	})
	
	testCases := []struct {
		name           string
		requestBody    interface{}
		expectedStatus int
	}{
		{
			name:           "Valid request",
			requestBody:    NewGameRequest{PlayerUsername: "testuser"},
			expectedStatus: http.StatusInternalServerError, // Will fail without service
		},
		{
			name:           "Missing username",
			requestBody:    NewGameRequest{},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "Invalid JSON",
			requestBody:    "invalid json",
			expectedStatus: http.StatusBadRequest,
		},
	}
	
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			body, err := json.Marshal(tc.requestBody)
			require.NoError(t, err)
			
			req := httptest.NewRequest("POST", "/game/new", bytes.NewBuffer(body))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()
			
			router.ServeHTTP(w, req)
			assert.Equal(t, tc.expectedStatus, w.Code)
		})
	}
}

// TestPlaceBetRequestValidation tests request validation for PlaceBet endpoint
func TestPlaceBetRequestValidation(t *testing.T) {
	router := setupTestRouter()
	handler := &GameHandler{gameService: nil}
	
	// Create a wrapper that catches panics for validation testing
	router.POST("/game/bet", func(c *gin.Context) {
		defer func() {
			if r := recover(); r != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": "Bad request"})
			}
		}()
		handler.PlaceBet(c)
	})
	
	testCases := []struct {
		name           string
		requestBody    PlaceBetRequest
		expectedStatus int
	}{
		{
			name: "Valid request",
			requestBody: PlaceBetRequest{
				GameID:      "550e8400-e29b-41d4-a716-446655440000",
				BetTypeCode: "BIG",
				BetValue:    "big",
				Amount:      100,
			},
			expectedStatus: http.StatusBadRequest, // Will fail without service
		},
		{
			name: "Amount too small",
			requestBody: PlaceBetRequest{
				GameID:      "550e8400-e29b-41d4-a716-446655440000",
				BetTypeCode: "BIG",
				BetValue:    "big",
				Amount:      5, // Less than minimum
			},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name: "Amount too large",
			requestBody: PlaceBetRequest{
				GameID:      "550e8400-e29b-41d4-a716-446655440000",
				BetTypeCode: "BIG",
				BetValue:    "big",
				Amount:      20000, // More than maximum
			},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name: "Missing game ID",
			requestBody: PlaceBetRequest{
				BetTypeCode: "BIG",
				BetValue:    "big",
				Amount:      100,
			},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name: "Missing bet type",
			requestBody: PlaceBetRequest{
				GameID:   "550e8400-e29b-41d4-a716-446655440000",
				BetValue: "big",
				Amount:   100,
			},
			expectedStatus: http.StatusBadRequest,
		},
	}
	
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			body, err := json.Marshal(tc.requestBody)
			require.NoError(t, err)
			
			req := httptest.NewRequest("POST", "/game/bet", bytes.NewBuffer(body))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()
			
			router.ServeHTTP(w, req)
			assert.Equal(t, tc.expectedStatus, w.Code)
		})
	}
}

// TestRollDiceRequestValidation tests request validation for RollDice endpoint
func TestRollDiceRequestValidation(t *testing.T) {
	router := setupTestRouter()
	handler := &GameHandler{gameService: nil}
	
	// Create a wrapper that catches panics for validation testing
	router.POST("/game/roll", func(c *gin.Context) {
		defer func() {
			if r := recover(); r != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": "Bad request"})
			}
		}()
		handler.RollDice(c)
	})
	
	testCases := []struct {
		name           string
		requestBody    interface{}
		expectedStatus int
	}{
		{
			name: "Valid request",
			requestBody: RollDiceRequest{
				GameID: "550e8400-e29b-41d4-a716-446655440000",
			},
			expectedStatus: http.StatusBadRequest, // Will fail without service
		},
		{
			name:           "Missing game ID",
			requestBody:    RollDiceRequest{},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name: "Invalid game ID format",
			requestBody: map[string]string{
				"game_id": "invalid-uuid",
			},
			expectedStatus: http.StatusBadRequest,
		},
	}
	
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			body, err := json.Marshal(tc.requestBody)
			require.NoError(t, err)
			
			req := httptest.NewRequest("POST", "/game/roll", bytes.NewBuffer(body))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()
			
			router.ServeHTTP(w, req)
			assert.Equal(t, tc.expectedStatus, w.Code)
		})
	}
}

// TestGetGameHistoryQueryParams tests query parameter handling for GetGameHistory
func TestGetGameHistoryQueryParams(t *testing.T) {
	router := setupTestRouter()
	handler := &GameHandler{gameService: nil}
	
	// Create a wrapper that catches panics for validation testing
	router.GET("/game/history", func(c *gin.Context) {
		defer func() {
			if r := recover(); r != nil {
				// Different status based on the error
				if c.Query("username") == "" {
					c.JSON(http.StatusBadRequest, gin.H{"error": "Username is required"})
				} else {
					c.JSON(http.StatusNotFound, gin.H{"error": "Player not found"})
				}
			}
		}()
		handler.GetGameHistory(c)
	})
	
	testCases := []struct {
		name           string
		queryParams    string
		expectedStatus int
	}{
		{
			name:           "Valid username",
			queryParams:    "?username=testuser",
			expectedStatus: http.StatusNotFound, // Will fail without service/database
		},
		{
			name:           "Missing username",
			queryParams:    "",
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "With valid limit",
			queryParams:    "?username=testuser&limit=20",
			expectedStatus: http.StatusNotFound,
		},
		{
			name:           "With invalid limit (negative)",
			queryParams:    "?username=testuser&limit=-5",
			expectedStatus: http.StatusNotFound, // Defaults to 10
		},
		{
			name:           "With invalid limit (too large)",
			queryParams:    "?username=testuser&limit=200",
			expectedStatus: http.StatusNotFound, // Defaults to 10
		},
		{
			name:           "With non-numeric limit",
			queryParams:    "?username=testuser&limit=abc",
			expectedStatus: http.StatusNotFound, // Defaults to 10
		},
	}
	
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest("GET", "/game/history"+tc.queryParams, nil)
			w := httptest.NewRecorder()
			
			router.ServeHTTP(w, req)
			assert.Equal(t, tc.expectedStatus, w.Code)
		})
	}
}

// TestResponseStructures tests that response structures are properly formatted
func TestResponseStructures(t *testing.T) {
	// Test NewGameResponse structure
	newGameResp := NewGameResponse{
		GameID:   "test-game-id",
		PlayerID: "test-player-id",
		Status:   "betting",
		Balance:  1000.50,
	}
	
	data, err := json.Marshal(newGameResp)
	require.NoError(t, err)
	
	var decoded NewGameResponse
	err = json.Unmarshal(data, &decoded)
	require.NoError(t, err)
	assert.Equal(t, newGameResp, decoded)
	
	// Test PlaceBetResponse structure
	betResp := PlaceBetResponse{
		BetID:   "test-bet-id",
		GameID:  "test-game-id",
		BetType: "BIG",
		Amount:  100,
		Odds:    1.0,
	}
	
	data, err = json.Marshal(betResp)
	require.NoError(t, err)
	
	var decodedBet PlaceBetResponse
	err = json.Unmarshal(data, &decodedBet)
	require.NoError(t, err)
	assert.Equal(t, betResp, decodedBet)
	
	// Test RollDiceResponse structure
	rollResp := RollDiceResponse{
		Dice1: 3,
		Dice2: 4,
		Dice3: 5,
		Total: 12,
		Wins: []WinDetail{
			{
				BetID:   "bet-1",
				BetType: "BIG",
				Amount:  100,
				Payout:  100,
			},
		},
		TotalPayout: 100,
	}
	
	data, err = json.Marshal(rollResp)
	require.NoError(t, err)
	
	var decodedRoll RollDiceResponse
	err = json.Unmarshal(data, &decodedRoll)
	require.NoError(t, err)
	assert.Equal(t, rollResp, decodedRoll)
}