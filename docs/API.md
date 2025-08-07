# API Documentation

## Base URL
```
http://localhost:8080/api/v1
```

## Authentication
Currently no authentication is required (single-player mode).

## Headers
All requests should include:
```
Content-Type: application/json
```

## Error Response Format
```json
{
  "error": "Error message description"
}
```

## Endpoints

### 1. Health Check

Check if the service is running.

**Endpoint:** `GET /health`

**Response:**
```json
{
  "status": "healthy"
}
```

### 2. Create New Game

Start a new game session for a player.

**Endpoint:** `POST /game/new`

**Request Body:**
```json
{
  "player_username": "string" // Required
}
```

**Response:**
```json
{
  "game_id": "550e8400-e29b-41d4-a716-446655440000",
  "player_id": "550e8400-e29b-41d4-a716-446655440001",
  "status": "betting",
  "balance": 10000.00
}
```

**Status Codes:**
- `200 OK` - Game created successfully
- `400 Bad Request` - Invalid request body
- `500 Internal Server Error` - Server error

### 3. Place Bet

Place a bet on the current game.

**Endpoint:** `POST /game/bet`

**Request Body:**
```json
{
  "game_id": "string",       // Required, UUID format
  "bet_type_code": "string", // Required, e.g., "BIG", "SMALL", "SUM_10"
  "bet_value": "string",     // Required, bet value detail
  "amount": 100.00          // Required, min: 10, max: 10000
}
```

**Response:**
```json
{
  "bet_id": "550e8400-e29b-41d4-a716-446655440002",
  "game_id": "550e8400-e29b-41d4-a716-446655440000",
  "bet_type": "BIG",
  "amount": 100.00,
  "odds": 1.0
}
```

**Status Codes:**
- `200 OK` - Bet placed successfully
- `400 Bad Request` - Invalid request or insufficient balance
- `404 Not Found` - Game not found

**Business Rules:**
- Minimum bet: 10
- Maximum bet: 10,000
- Maximum total bet per game: 50,000
- Can only bet when game status is "betting"
- Player balance must be sufficient

### 4. Roll Dice

Roll the dice and determine winners.

**Endpoint:** `POST /game/roll`

**Request Body:**
```json
{
  "game_id": "string" // Required, UUID format
}
```

**Response:**
```json
{
  "dice1": 3,
  "dice2": 4,
  "dice3": 5,
  "total": 12,
  "wins": [
    {
      "bet_id": "550e8400-e29b-41d4-a716-446655440002",
      "bet_type": "大",
      "amount": 100.00,
      "payout": 100.00
    }
  ],
  "total_payout": 100.00
}
```

**Status Codes:**
- `200 OK` - Dice rolled successfully
- `400 Bad Request` - Invalid game state or ID
- `404 Not Found` - Game not found

### 5. Get Game History

Retrieve game history for a player.

**Endpoint:** `GET /game/history`

**Query Parameters:**
- `username` (required) - Player username
- `limit` (optional) - Number of records to return (default: 10, max: 100)

**Example:** `/game/history?username=player123&limit=20`

**Response:**
```json
{
  "history": [
    {
      "game_id": "550e8400-e29b-41d4-a716-446655440000",
      "status": "finished",
      "total_bet": 300.00,
      "total_payout": 150.00,
      "created_at": "2024-01-01 12:00:00",
      "bets": [
        {
          "bet_type": "大",
          "bet_value": "big",
          "amount": 100.00,
          "payout": 100.00,
          "is_win": true
        },
        {
          "bet_type": "單骰1",
          "bet_value": "1",
          "amount": 100.00,
          "payout": 0.00,
          "is_win": false
        },
        {
          "bet_type": "總和12",
          "bet_value": "12",
          "amount": 100.00,
          "payout": 50.00,
          "is_win": true
        }
      ]
    }
  ],
  "count": 1
}
```

**Status Codes:**
- `200 OK` - History retrieved successfully
- `400 Bad Request` - Missing username
- `404 Not Found` - Player not found

## Bet Types Reference

### Size Bets (1:1 payout)
- `BIG` - Total 11-17 (excluding triples)
- `SMALL` - Total 4-10 (excluding triples)

### Parity Bets (1:1 payout)
- `ODD` - Odd total
- `EVEN` - Even total

### Sum Bets (Various payouts)
- `SUM_4` - Total equals 4 (60:1)
- `SUM_5` - Total equals 5 (30:1)
- `SUM_6` - Total equals 6 (17:1)
- `SUM_7` - Total equals 7 (12:1)
- `SUM_8` - Total equals 8 (8:1)
- `SUM_9` - Total equals 9 (6:1)
- `SUM_10` - Total equals 10 (6:1)
- `SUM_11` - Total equals 11 (6:1)
- `SUM_12` - Total equals 12 (6:1)
- `SUM_13` - Total equals 13 (8:1)
- `SUM_14` - Total equals 14 (12:1)
- `SUM_15` - Total equals 15 (17:1)
- `SUM_16` - Total equals 16 (30:1)
- `SUM_17` - Total equals 17 (60:1)

### Single Dice Bets (1:1, 2:1, or 3:1 depending on matches)
- `SINGLE_1` through `SINGLE_6` - At least one die shows the number

### Double Dice Bets (10:1 payout)
- `DOUBLE_1` through `DOUBLE_6` - At least two dice show the number

### Triple Dice Bets
- `TRIPLE_1` through `TRIPLE_6` - All three dice show the number (180:1)
- `ANY_TRIPLE` - Any triple (30:1)

### Combination Bets (6:1 payout)
- `COMBO_1_2` through `COMBO_5_6` - Two specific different numbers appear

## Example Game Flow

### 1. Create a new game
```bash
curl -X POST http://localhost:8080/api/v1/game/new \
  -H "Content-Type: application/json" \
  -d '{"player_username": "testplayer"}'
```

### 2. Place bets
```bash
curl -X POST http://localhost:8080/api/v1/game/bet \
  -H "Content-Type: application/json" \
  -d '{
    "game_id": "YOUR_GAME_ID",
    "bet_type_code": "BIG",
    "bet_value": "big",
    "amount": 100
  }'
```

### 3. Roll dice
```bash
curl -X POST http://localhost:8080/api/v1/game/roll \
  -H "Content-Type: application/json" \
  -d '{"game_id": "YOUR_GAME_ID"}'
```

### 4. Check history
```bash
curl -X GET "http://localhost:8080/api/v1/game/history?username=testplayer&limit=10"
```

## Rate Limiting
Currently no rate limiting is implemented.

## CORS
CORS is enabled for all origins in development mode.