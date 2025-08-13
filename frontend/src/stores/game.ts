import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import type { 
  GameSession, 
  BetRequest, 
  BetResponse, 
  DiceResult, 
  GameHistory 
} from '@/services/api'
import { gameApi } from '@/services/api'
import { getBetTypeByCode } from '@/utils/betTypes'

export interface PlayerBet {
  betType: string
  betValue: string
  amount: number
  odds: number
  betId?: string
}

export const useGameStore = defineStore('game', () => {
  // State
  const currentGame = ref<GameSession | null>(null)
  const playerName = ref<string>('')
  const playerBalance = ref<number>(10000)
  const currentBets = ref<PlayerBet[]>([])
  const diceResult = ref<DiceResult | null>(null)
  const gameHistory = ref<GameHistory[]>([])
  const isRolling = ref<boolean>(false)
  const isLoading = ref<boolean>(false)
  const error = ref<string>('')

  // Game State
  const gameStatus = ref<'idle' | 'betting' | 'rolling' | 'finished'>('idle')
  const showRollModal = ref<boolean>(false)

  // Computed
  const totalBetAmount = computed(() => {
    return currentBets.value.reduce((total, bet) => total + bet.amount, 0)
  })

  const canPlaceBet = computed(() => {
    return gameStatus.value === 'betting' && !isLoading.value
  })

  const canRoll = computed(() => {
    return gameStatus.value === 'betting' && currentBets.value.length > 0 && !isLoading.value
  })

  const hasActiveBets = computed(() => {
    return currentBets.value.length > 0
  })

  const totalPayout = computed(() => {
    return diceResult.value?.total_payout || 0
  })

  // Actions
  async function startNewGame(username: string) {
    try {
      isLoading.value = true
      error.value = ''
      
      const gameSession = await gameApi.createNewGame(username)
      
      currentGame.value = gameSession
      playerName.value = username
      playerBalance.value = gameSession.balance
      gameStatus.value = 'betting'
      
      // Reset game state
      currentBets.value = []
      diceResult.value = null
      
    } catch (err: any) {
      error.value = err.response?.data?.error || '創建遊戲失敗'
      throw err
    } finally {
      isLoading.value = false
    }
  }

  async function placeBet(betTypeCode: string, betValue: string, amount: number) {
    if (!currentGame.value || !canPlaceBet.value) {
      throw new Error('無法下注：遊戲狀態不正確')
    }

    if (amount < 10 || amount > 10000) {
      throw new Error('投注金額必須在 10 到 10,000 之間')
    }

    if (totalBetAmount.value + amount > playerBalance.value) {
      throw new Error('餘額不足')
    }

    try {
      isLoading.value = true
      error.value = ''

      const betRequest: BetRequest = {
        game_id: currentGame.value.game_id,
        bet_type_code: betTypeCode,
        bet_value: betValue,
        amount: amount
      }

      const betResponse = await gameApi.placeBet(betRequest)
      
      // Check if bet type already exists
      const existingBetIndex = currentBets.value.findIndex(bet => 
        bet.betType === betTypeCode && bet.betValue === betValue
      )
      
      if (existingBetIndex !== -1) {
        // Update existing bet amount
        currentBets.value[existingBetIndex].amount += amount
      } else {
        // Add new bet to current bets
        const betType = getBetTypeByCode(betTypeCode)
        currentBets.value.push({
          betType: betTypeCode, // Store the code for consistency
          betValue,
          amount,
          odds: betResponse.odds,
          betId: betResponse.bet_id
        })
      }

      // Update balance
      playerBalance.value -= amount

    } catch (err: any) {
      error.value = err.response?.data?.error || '下注失敗'
      throw err
    } finally {
      isLoading.value = false
    }
  }

  async function rollDice() {
    if (!currentGame.value || !canRoll.value) {
      throw new Error('無法擲骰：遊戲狀態不正確或沒有投注')
    }

    try {
      isLoading.value = true
      isRolling.value = true
      error.value = ''
      gameStatus.value = 'rolling'

      const result = await gameApi.rollDice(currentGame.value.game_id)
      
      diceResult.value = result
      playerBalance.value += result.total_payout
      gameStatus.value = 'finished'

    } catch (err: any) {
      error.value = err.response?.data?.error || '擲骰失敗'
      gameStatus.value = 'betting' // Reset to betting on error
      throw err
    } finally {
      isLoading.value = false
      isRolling.value = false
    }
  }

  async function loadGameHistory(limit: number = 10) {
    if (!playerName.value) {
      return
    }

    try {
      isLoading.value = true
      error.value = ''

      const historyResponse = await gameApi.getGameHistory(playerName.value, limit)
      gameHistory.value = historyResponse.history

    } catch (err: any) {
      error.value = err.response?.data?.error || '載入歷史記錄失敗'
      throw err
    } finally {
      isLoading.value = false
    }
  }

  function clearBets() {
    if (gameStatus.value !== 'betting') {
      return
    }
    
    // Refund bet amounts
    const refundAmount = totalBetAmount.value
    playerBalance.value += refundAmount
    
    // Clear bets
    currentBets.value = []
  }

  function resetGame() {
    currentGame.value = null
    currentBets.value = []
    diceResult.value = null
    gameStatus.value = 'idle'
    isRolling.value = false
    isLoading.value = false
    error.value = ''
  }

  async function startNewRound() {
    if (!playerName.value) return
    
    try {
      isLoading.value = true
      error.value = ''
      
      // Create a new game session for the new round
      const newGameSession = await gameApi.createNewGame(playerName.value)
      
      // Update current game and reset local state
      currentGame.value = newGameSession
      currentBets.value = []
      diceResult.value = null
      gameStatus.value = 'betting'
      playerBalance.value = newGameSession.balance
      
    } catch (err: any) {
      error.value = err.response?.data?.error || '開始新回合失敗'
      throw err
    } finally {
      isLoading.value = false
    }
  }

  // Remove a specific bet
  function removeBet(index: number) {
    if (gameStatus.value !== 'betting' || index < 0 || index >= currentBets.value.length) {
      return
    }

    const bet = currentBets.value[index]
    playerBalance.value += bet.amount
    currentBets.value.splice(index, 1)
  }

  // Check if a bet type is already placed
  function hasBetType(betTypeCode: string): boolean {
    return currentBets.value.some(bet => bet.betType === betTypeCode)
  }

  // Get bet amount for a specific bet type
  function getBetAmount(betTypeCode: string): number {
    const bet = currentBets.value.find(bet => bet.betType === betTypeCode)
    return bet?.amount || 0
  }

  return {
    // State
    currentGame,
    playerName,
    playerBalance,
    currentBets,
    diceResult,
    gameHistory,
    isRolling,
    isLoading,
    error,
    gameStatus,
    showRollModal,
    
    // Computed
    totalBetAmount,
    canPlaceBet,
    canRoll,
    hasActiveBets,
    totalPayout,
    
    // Actions
    startNewGame,
    placeBet,
    rollDice,
    loadGameHistory,
    clearBets,
    resetGame,
    startNewRound,
    removeBet,
    hasBetType,
    getBetAmount
  }
})