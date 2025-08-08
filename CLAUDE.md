# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

This is a Sic Bo (骰寶) web game implementation with a single-player mode. The project consists of a Go backend with Vue.js frontend. The backend provides RESTful APIs for game management, betting, dice rolling, and player history.

### Tech Stack
- **Backend**: Go 1.24+, Gin web framework, Ent ORM, PostgreSQL
- **Frontend**: Vue.js 3, TypeScript, Pinia, Vite, Tailwind CSS
- **Database**: PostgreSQL 15+ with automatic migrations
- **API**: RESTful JSON endpoints under `/api/v1/`
- **Deployment**: Docker Compose with multi-stage builds

## Key Commands

### Backend Development
```bash
# Run server from backend/ directory
cd backend && go run cmd/server/main.go
# or
cd backend && make run

# Run all tests
cd backend && go test ./...
# or 
cd backend && make test

# Run specific test package
cd backend && go test ./internal/services
cd backend && go test ./internal/api/handlers

# Run tests with verbose output
cd backend && go test -v ./internal/services

# Generate Ent code after schema changes
cd backend && go generate ./ent
# or
cd backend && make generate

# Clean dependencies
cd backend && go mod tidy
```

### Frontend Development
```bash
# Install dependencies
cd frontend && npm install

# Run development server (Vite with hot reload)
cd frontend && npm run dev

# Build for production
cd frontend && npm run build

# Type checking
cd frontend && npm run type-check

# Lint and format code
cd frontend && npm run lint
cd frontend && npm run format
```

### Docker Deployment
```bash
# Build and run all services (PostgreSQL, backend, frontend)
docker compose up --build -d

# View logs
docker compose logs -f

# Stop all services
docker compose down

# Clean up volumes
docker compose down -v
```

## Architecture Overview

### Project Structure
```
scibo-demo/
├── backend/                   # Go backend service
│   ├── cmd/server/            # Application entry point
│   ├── ent/schema/            # Database schema definitions
│   ├── internal/              
│   │   ├── api/handlers/      # HTTP request handlers
│   │   ├── api/middleware/    # HTTP middleware
│   │   ├── config/            # Configuration management
│   │   ├── database/          # Database connection and seeding
│   │   └── services/          # Business logic layer
│   └── Dockerfile             # Multi-stage Docker build
├── frontend/                   # Vue.js frontend application
│   ├── src/
│   │   ├── components/        # Vue components
│   │   ├── stores/            # Pinia state management
│   │   ├── api/               # API client services
│   │   └── views/             # Page components
│   ├── nginx.conf             # Production nginx config
│   └── Dockerfile             # Multi-stage Docker build
└── docker-compose.yml         # Multi-service orchestration
```

### Backend Architecture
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

**Backend Patterns**:
- Schema definitions in `backend/ent/schema/`
- Generated code provides type-safe queries
- Use transactions for balance updates: `client.Tx(ctx)`
- Expose `Client` field in services for handler access
- Return `fmt.Errorf` with context for service layer errors
- HTTP handlers convert service errors to appropriate status codes

**Frontend Patterns**:
- Pinia stores for state management (`frontend/src/stores/`)
- Composables for reusable logic
- TypeScript for type safety
- Tailwind CSS for styling
- Axios for API calls with interceptors

**Testing Strategy**:
- Backend: Unit tests for services focus on business logic
- Backend: Handler tests use panic recovery for validation testing
- Backend: Mock services with nil clients for HTTP validation tests
- Backend: Test combination logic thoroughly due to complex betting rules
- Frontend: Component testing with Vitest (when implemented)

## Environment Configuration

### Backend Configuration
Copy `backend/.env.example` to `backend/.env`:
```bash
SERVER_PORT=8080
DATABASE_URL=postgres://postgres:postgres@localhost:5432/sicbo?sslmode=disable
ENVIRONMENT=development
```

### Frontend Configuration
Frontend uses Vite environment variables:
- Development: `frontend/.env.development`
- Production: Build-time configuration
```bash
VITE_API_BASE_URL=http://localhost:8080/api/v1
```

### Docker Configuration
Environment variables are set in `docker-compose.yml`:
- PostgreSQL credentials
- Backend database connection
- Service ports (8080 backend, 8081 frontend, 5432 PostgreSQL)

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

## Recent Session State Management Fix

The game now creates a new game session for each round instead of resetting existing sessions. This prevents the "game session is not accepting bets" error and duplicate key constraint violations with dice_results. Each game round is independent with its own session ID.