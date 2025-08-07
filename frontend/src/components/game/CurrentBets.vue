<template>
  <div class="card">
    <div class="flex justify-between items-center mb-4">
      <h3 class="text-xl font-bold text-white">目前投注</h3>
      <div class="text-sm text-gray-300">
        共 {{ gameStore.currentBets.length }} 項投注 • 總額 ${{ gameStore.totalBetAmount.toLocaleString() }}
      </div>
    </div>

    <!-- No Bets State -->
    <div v-if="gameStore.currentBets.length === 0" class="text-center py-8">
      <div class="text-gray-400 mb-4">
        <svg class="w-16 h-16 mx-auto mb-4" fill="currentColor" viewBox="0 0 20 20">
          <path fill-rule="evenodd" d="M4 4a2 2 0 00-2 2v8a2 2 0 002 2h12a2 2 0 002-2V6a2 2 0 00-2-2H4zm0 2v8h12V6H4z" clip-rule="evenodd" />
        </svg>
        尚未投注
      </div>
      <p class="text-gray-400 text-sm">點擊投注區域開始下注</p>
    </div>

    <!-- Bets List -->
    <div v-else class="space-y-3 max-h-64 overflow-y-auto">
      <div 
        v-for="(bet, index) in gameStore.currentBets" 
        :key="`bet-${index}-${bet.betType}-${bet.betValue}`"
        class="bet-item"
        :class="{
          'winner': isWinningBet(bet),
          'loser': isLosingBet(bet)
        }"
      >
        <!-- Bet Info -->
        <div class="bet-info">
          <div class="bet-header">
            <div class="bet-type">{{ getBetDisplayName(bet) }}</div>
            <div class="bet-amount">${{ bet.amount.toLocaleString() }}</div>
          </div>
          
          <div class="bet-details">
            <div class="bet-odds">賠率 {{ getBetOdds(bet) }}:1</div>
            <div class="potential-payout">
              可贏 <span class="payout-amount">${{ (bet.amount * getBetOdds(bet)).toLocaleString() }}</span>
            </div>
          </div>
        </div>

        <!-- Result (if game finished) -->
        <div v-if="gameStore.gameStatus === 'finished'" class="bet-result">
          <div v-if="isWinningBet(bet)" class="win-result">
            <svg class="w-5 h-5" fill="currentColor" viewBox="0 0 20 20">
              <path fill-rule="evenodd" d="M16.707 5.293a1 1 0 010 1.414l-8 8a1 1 0 01-1.414 0l-4-4a1 1 0 011.414-1.414L8 12.586l7.293-7.293a1 1 0 011.414 0z" clip-rule="evenodd" />
            </svg>
            <div class="result-text">
              <div class="text-green-400 font-semibold">中獎</div>
              <div class="text-green-300 text-sm">+${{ getWinAmount(bet).toLocaleString() }}</div>
            </div>
          </div>
          
          <div v-else class="lose-result">
            <svg class="w-5 h-5" fill="currentColor" viewBox="0 0 20 20">
              <path fill-rule="evenodd" d="M4.293 4.293a1 1 0 011.414 0L10 8.586l4.293-4.293a1 1 0 111.414 1.414L11.414 10l4.293 4.293a1 1 0 01-1.414 1.414L10 11.414l-4.293 4.293a1 1 0 01-1.414-1.414L8.586 10 4.293 5.707a1 1 0 010-1.414z" clip-rule="evenodd" />
            </svg>
            <div class="result-text">
              <div class="text-red-400 font-semibold">未中</div>
              <div class="text-red-300 text-sm">-${{ bet.amount.toLocaleString() }}</div>
            </div>
          </div>
        </div>

        <!-- Remove Bet Button (only during betting phase) -->
        <button 
          v-if="gameStore.gameStatus === 'betting'"
          @click="removeBet(index)"
          class="remove-bet-btn"
          title="移除此投注"
        >
          <svg class="w-4 h-4" fill="currentColor" viewBox="0 0 20 20">
            <path fill-rule="evenodd" d="M4.293 4.293a1 1 0 011.414 0L10 8.586l4.293-4.293a1 1 0 111.414 1.414L11.414 10l4.293 4.293a1 1 0 01-1.414 1.414L10 11.414l-4.293 4.293a1 1 0 01-1.414-1.414L8.586 10 4.293 5.707a1 1 0 010-1.414z" clip-rule="evenodd" />
          </svg>
        </button>
      </div>
    </div>

    <!-- Summary -->
    <div v-if="gameStore.currentBets.length > 0" class="border-t border-white/10 pt-4 mt-4">
      <div class="flex justify-between items-center text-sm">
        <div class="space-y-1">
          <div class="text-gray-300">投注項目：{{ gameStore.currentBets.length }}</div>
          <div class="text-gray-300">投注總額：<span class="font-semibold text-sicbo-red">${{ gameStore.totalBetAmount.toLocaleString() }}</span></div>
        </div>
        
        <div v-if="gameStore.gameStatus === 'finished'" class="space-y-1 text-right">
          <div class="text-gray-300">總派彩：<span class="font-semibold text-sicbo-green">${{ totalWinnings.toLocaleString() }}</span></div>
          <div class="text-gray-300">
            總損益：
            <span 
              :class="netProfit >= 0 ? 'text-sicbo-green' : 'text-sicbo-red'"
              class="font-semibold"
            >
              {{ netProfit >= 0 ? '+' : '' }}${{ netProfit.toLocaleString() }}
            </span>
          </div>
        </div>
        
        <div v-else class="space-y-1 text-right">
          <div class="text-gray-300">最大可贏：<span class="font-semibold text-sicbo-gold">${{ maxPotentialWin.toLocaleString() }}</span></div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useGameStore } from '@/stores/game'
import { BET_TYPES, type BetTypeConfig } from '@/utils/betTypes'
import type { PlayerBet } from '@/stores/game'

const gameStore = useGameStore()

const totalWinnings = computed(() => {
  if (!gameStore.diceResult) return 0
  return gameStore.diceResult.total_payout || 0
})

const netProfit = computed(() => {
  return totalWinnings.value - gameStore.totalBetAmount
})

const maxPotentialWin = computed(() => {
  return gameStore.currentBets.reduce((total, bet) => {
    const odds = getBetOdds(bet)
    return total + (bet.amount * odds)
  }, 0)
})

function getBetDisplayName(bet: PlayerBet): string {
  const betType = BET_TYPES.find(bt => bt.code === bet.betType)
  return betType ? betType.name : bet.betValue || bet.betType
}

function getBetOdds(bet: PlayerBet): number {
  const betType = BET_TYPES.find(bt => bt.code === bet.betType)
  return betType ? betType.odds : 1
}

function isWinningBet(bet: PlayerBet): boolean {
  if (!gameStore.diceResult || gameStore.gameStatus !== 'finished') return false
  return gameStore.diceResult.wins.some(win => 
    win.bet_type === bet.betType || win.bet_type === bet.betValue
  )
}

function isLosingBet(bet: PlayerBet): boolean {
  if (!gameStore.diceResult || gameStore.gameStatus !== 'finished') return false
  return !isWinningBet(bet)
}

function getWinAmount(bet: PlayerBet): number {
  if (!gameStore.diceResult || !isWinningBet(bet)) return 0
  const win = gameStore.diceResult.wins.find(w => 
    w.bet_type === bet.betType || w.bet_type === bet.betValue
  )
  return win ? win.payout : 0
}

function removeBet(index: number) {
  gameStore.removeBet(index)
}
</script>

<style scoped>
.bet-item {
  @apply bg-white/5 border border-white/10 rounded-lg p-3 relative;
  @apply transition-all duration-200 hover:bg-white/10;
}

.bet-item.winner {
  @apply border-green-500/50 bg-green-900/20;
}

.bet-item.loser {
  @apply border-red-500/30 bg-red-900/10;
}

.bet-info {
  @apply pr-8;
}

.bet-header {
  @apply flex justify-between items-center mb-2;
}

.bet-type {
  @apply text-white font-semibold;
}

.bet-amount {
  @apply text-sicbo-gold font-bold;
}

.bet-details {
  @apply flex justify-between items-center text-sm;
}

.bet-odds {
  @apply text-gray-300;
}

.potential-payout {
  @apply text-gray-300;
}

.payout-amount {
  @apply text-sicbo-green font-semibold;
}

.bet-result {
  @apply absolute top-3 right-3 flex items-center space-x-2;
}

.win-result, .lose-result {
  @apply flex items-center space-x-2;
}

.win-result svg {
  @apply text-green-400;
}

.lose-result svg {
  @apply text-red-400;
}

.result-text {
  @apply text-xs;
}

.remove-bet-btn {
  @apply absolute top-2 right-2 w-6 h-6 flex items-center justify-center;
  @apply text-gray-400 hover:text-red-400 hover:bg-red-900/20 rounded;
  @apply transition-colors duration-200;
}

/* Custom scrollbar */
.space-y-3 {
  scrollbar-width: thin;
  scrollbar-color: rgba(255, 255, 255, 0.3) transparent;
}

.space-y-3::-webkit-scrollbar {
  width: 6px;
}

.space-y-3::-webkit-scrollbar-track {
  @apply bg-transparent;
}

.space-y-3::-webkit-scrollbar-thumb {
  @apply bg-white/30 rounded;
}

.space-y-3::-webkit-scrollbar-thumb:hover {
  @apply bg-white/40;
}

/* Mobile responsive */
@media (max-width: 768px) {
  .bet-item {
    @apply p-2;
  }
  
  .bet-info {
    @apply pr-6;
  }
  
  .bet-type, .bet-amount {
    @apply text-sm;
  }
  
  .bet-details {
    @apply text-xs;
  }
  
  .remove-bet-btn {
    @apply w-5 h-5;
  }
}
</style>