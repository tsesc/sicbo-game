import axios from 'axios'
import type { AxiosInstance, AxiosResponse } from 'axios'

// API Types
export interface Player {
  id: string
  username: string
  balance: number
  status: string
}

export interface GameSession {
  game_id: string
  player_id: string
  status: 'betting' | 'rolling' | 'finished' | 'cancelled'
  balance: number
}

export interface BetRequest {
  game_id: string
  bet_type_code: string
  bet_value: string
  amount: number
}

export interface BetResponse {
  bet_id: string
  game_id: string
  bet_type: string
  amount: number
  odds: number
}

export interface DiceResult {
  dice1: number
  dice2: number
  dice3: number
  total: number
  wins: WinDetail[]
  total_payout: number
}

export interface WinDetail {
  bet_id: string
  bet_type: string
  amount: number
  payout: number
}

export interface GameHistory {
  game_id: string
  status: string
  total_bet: number
  total_payout: number
  created_at: string
  bets: BetDetail[]
}

export interface BetDetail {
  bet_type: string
  bet_value: string
  amount: number
  payout: number
  is_win: boolean
}

export interface HistoryResponse {
  history: GameHistory[]
  count: number
}

// API Client Configuration
class ApiClient {
  private client: AxiosInstance

  constructor() {
    this.client = axios.create({
      baseURL: '/api/v1',
      timeout: 10000,
      headers: {
        'Content-Type': 'application/json',
      },
    })

    // Request interceptor
    this.client.interceptors.request.use(
      (config) => {
        console.log(`API Request: ${config.method?.toUpperCase()} ${config.url}`)
        return config
      },
      (error) => {
        return Promise.reject(error)
      }
    )

    // Response interceptor
    this.client.interceptors.response.use(
      (response: AxiosResponse) => {
        console.log(`API Response: ${response.status} ${response.config.url}`)
        return response
      },
      (error) => {
        console.error('API Error:', error.response?.data || error.message)
        return Promise.reject(error)
      }
    )
  }

  // Health Check
  async healthCheck(): Promise<{ status: string }> {
    const response = await this.client.get('/health')
    return response.data
  }

  // Game Management
  async createNewGame(playerUsername: string): Promise<GameSession> {
    const response = await this.client.post('/game/new', {
      player_username: playerUsername,
    })
    return response.data
  }

  async placeBet(betRequest: BetRequest): Promise<BetResponse> {
    const response = await this.client.post('/game/bet', betRequest)
    return response.data
  }

  async rollDice(gameId: string): Promise<DiceResult> {
    const response = await this.client.post('/game/roll', {
      game_id: gameId,
    })
    return response.data
  }

  async resetGameRound(gameId: string): Promise<{ game_id: string; status: string; message: string }> {
    const response = await this.client.post('/game/reset', {
      game_id: gameId,
    })
    return response.data
  }

  async getGameHistory(
    username: string,
    limit: number = 10
  ): Promise<HistoryResponse> {
    const response = await this.client.get('/game/history', {
      params: { username, limit },
    })
    return response.data
  }
}

// Export singleton instance
export const apiClient = new ApiClient()

// Export API methods for easier access
export const gameApi = {
  healthCheck: () => apiClient.healthCheck(),
  createNewGame: (username: string) => apiClient.createNewGame(username),
  placeBet: (bet: BetRequest) => apiClient.placeBet(bet),
  rollDice: (gameId: string) => apiClient.rollDice(gameId),
  resetGameRound: (gameId: string) => apiClient.resetGameRound(gameId),
  getGameHistory: (username: string, limit?: number) => 
    apiClient.getGameHistory(username, limit),
}