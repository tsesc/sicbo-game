# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

This is a Sic Bo (骰寶) web game implementation with a single-player mode. The project consists of a Go backend with Vue.js frontend (frontend not yet implemented). The backend provides RESTful APIs for game management, betting, dice rolling, and player history.

### Tech Stack
- **Backend**: Go 1.21+, Gin web framework, Ent ORM, PostgreSQL
- **Database**: PostgreSQL 15+ with automatic migrations
- **API**: RESTful JSON endpoints under `/api/v1/`

## Key Commands

All commands should be run from the `backend/` directory:

### Development & Testing
```bash
# Run server (use this instead of building during development/testing)
go run cmd/server/main.go
# or
make run

# Run all tests
go test ./...
# or 
make test

# Run specific test package
go test ./internal/services
go test ./internal/api/handlers

# Run tests with verbose output
go test -v ./internal/services

# Generate Ent code after schema changes
go generate ./ent
# or
make generate

# Clean dependencies
go mod tidy
```

### Database Setup
```bash
# Start PostgreSQL via Docker
docker-compose up -d postgres

# Database migrations happen automatically on server startup
# Check .env.example for connection settings
```

## Architecture Overview

### Layered Architecture
The backend follows a clean architecture pattern:

1. **Handler Layer** (`internal/api/handlers/`): HTTP request/response handling
2. **Service Layer** (`internal/services/`): Business logic and game rules
3. **Repository Layer** (Ent ORM): Data access and persistence
4. **Database Layer**: PostgreSQL with 7 main entities

### Key Components

**Entities (7 main tables)**:
- `Player`: User accounts with balance management
- `GameSession`: Individual game rounds with status tracking
- `BetType`: Predefined betting options (45+ types including BIG/SMALL, sums, triples, etc.)
- `Bet`: Individual player bets within a game session
- `DiceResult`: Three dice results per game with combination analysis
- `Transaction`: Financial records for bets and payouts
- `GameStatistics`: Daily aggregated statistics

**Game Flow**:
1. Create new game session via `/api/v1/game/new`
2. Place multiple bets via `/api/v1/game/bet`
3. Roll dice via `/api/v1/game/roll` (determines winners and payouts)
4. View history via `/api/v1/game/history`

**Business Logic Features**:
- Crypto-secure random number generation for fair dice rolls
- Complex payout calculation supporting 45+ bet types
- Automatic balance management with transaction logging
- Combination type detection (triple > double > big/small priority)

### Important Code Patterns

**Ent ORM Usage**:
- Schema definitions in `ent/schema/`
- Generated code provides type-safe queries
- Use transactions for balance updates: `client.Tx(ctx)`
- Expose `Client` field in services for handler access

**Error Handling**:
- Return `fmt.Errorf` with context for service layer errors
- HTTP handlers convert service errors to appropriate status codes
- Database errors are wrapped with descriptive messages

**Testing Strategy**:
- Unit tests for services focus on business logic
- Handler tests use panic recovery for validation testing
- Mock services with nil clients for HTTP validation tests
- Test combination logic thoroughly due to complex betting rules

## Environment Configuration

Copy `.env.example` to `.env` and configure:
- `SERVER_PORT`: Default 8080
- `DATABASE_URL`: PostgreSQL connection string
- `ENVIRONMENT`: development/production

## Database Schema Notes

**Critical relationships**:
- One GameSession can have multiple Bets
- Each GameSession has exactly one DiceResult
- BetTypes are pre-seeded with all possible bet configurations
- Transactions track all balance changes

**Bet Type Priority Logic**:
When determining dice combinations, the priority is: Triple → Double → Big/Small. This affects payout calculations and is tested extensively.

**Seeding**:
The `database.SeedBetTypes()` function automatically populates all 45+ betting options on first startup, including odds and categories.

## API Structure

All endpoints are under `/api/v1/` with JSON request/response format:
- POST endpoints expect JSON body with validation
- GET endpoints use query parameters  
- Error responses: `{"error": "message"}`
- UUIDs are used for all entity IDs

The game supports traditional Sic Bo betting including: big/small (1:1), specific sums (6:1 to 60:1), singles (variable odds), doubles (10:1), triples (30:1 or 180:1), and combinations (6:1).