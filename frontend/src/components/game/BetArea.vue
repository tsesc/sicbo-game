<template>
  <div 
    class="bet-area"
    :class="[
      isActive ? 'active' : '',
      canPlaceBet ? 'hover:scale-105 cursor-pointer' : 'opacity-50 cursor-not-allowed',
      getBetAreaStyle()
    ]"
    @click="handleClick"
  >
    <!-- Bet Type Display -->
    <div class="bet-content">
      <div class="bet-name">{{ betType.name }}</div>
      <div class="bet-odds">{{ betType.odds }}:1</div>
      
      <!-- Current Bet Amount (if any) -->
      <div v-if="currentBetAmount > 0" class="current-bet">
        ${{ currentBetAmount.toLocaleString() }}
      </div>
    </div>
    
    <!-- Win/Loss Indicator -->
    <div v-if="showResult" class="result-indicator">
      <div v-if="isWinner" class="win-indicator">
        <svg class="w-4 h-4" fill="currentColor" viewBox="0 0 20 20">
          <path fill-rule="evenodd" d="M16.707 5.293a1 1 0 010 1.414l-8 8a1 1 0 01-1.414 0l-4-4a1 1 0 011.414-1.414L8 12.586l7.293-7.293a1 1 0 011.414 0z" clip-rule="evenodd" />
        </svg>
        <span class="text-xs">+${{ winAmount.toLocaleString() }}</span>
      </div>
      <div v-else class="lose-indicator">
        <svg class="w-4 h-4" fill="currentColor" viewBox="0 0 20 20">
          <path fill-rule="evenodd" d="M4.293 4.293a1 1 0 011.414 0L10 8.586l4.293-4.293a1 1 0 111.414 1.414L11.414 10l4.293 4.293a1 1 0 01-1.414 1.414L10 11.414l-4.293 4.293a1 1 0 01-1.414-1.414L8.586 10 4.293 5.707a1 1 0 010-1.414z" clip-rule="evenodd" />
        </svg>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useGameStore } from '@/stores/game'
import type { BetTypeConfig } from '@/utils/betTypes'

interface Props {
  betType: BetTypeConfig
  betAmount: number
}

interface Emits {
  (e: 'place-bet', betType: BetTypeConfig): void
}

const props = defineProps<Props>()
const emit = defineEmits<Emits>()

const gameStore = useGameStore()

const canPlaceBet = computed(() => {
  return gameStore.canPlaceBet && props.betAmount >= 10 && props.betAmount <= 10000
})

const currentBetAmount = computed(() => {
  const bet = gameStore.currentBets.find(b => b.betType === props.betType.code)
  return bet ? bet.amount : 0
})

const isActive = computed(() => currentBetAmount.value > 0)

const showResult = computed(() => {
  return gameStore.diceResult && gameStore.gameStatus === 'finished'
})

const isWinner = computed(() => {
  if (!gameStore.diceResult) return false
  return gameStore.diceResult.wins.some(win => win.bet_type === props.betType.code)
})

const winAmount = computed(() => {
  if (!gameStore.diceResult || !isWinner.value) return 0
  const win = gameStore.diceResult.wins.find(w => w.bet_type === props.betType.code)
  return win ? win.payout : 0
})

function getBetAreaStyle() {
  const category = props.betType.category
  const styles = {
    size: 'bg-gradient-to-br from-blue-600/80 to-blue-800/80 border-blue-400/30',
    parity: 'bg-gradient-to-br from-purple-600/80 to-purple-800/80 border-purple-400/30',
    sum: 'bg-gradient-to-br from-green-600/80 to-green-800/80 border-green-400/30',
    single: 'bg-gradient-to-br from-yellow-600/80 to-yellow-800/80 border-yellow-400/30',
    double: 'bg-gradient-to-br from-orange-600/80 to-orange-800/80 border-orange-400/30',
    triple: 'bg-gradient-to-br from-red-600/80 to-red-800/80 border-red-400/30',
    combination: 'bg-gradient-to-br from-indigo-600/80 to-indigo-800/80 border-indigo-400/30'
  }
  return styles[category] || 'bg-gradient-to-br from-gray-600/80 to-gray-800/80 border-gray-400/30'
}

function handleClick() {
  if (canPlaceBet.value) {
    emit('place-bet', props.betType)
  }
}
</script>

<style scoped>
.bet-area {
  @apply relative min-h-[60px] p-2 rounded-lg border backdrop-blur-sm transition-all duration-200;
  @apply flex flex-col justify-center items-center text-center text-white;
  @apply shadow-lg hover:shadow-xl;
}

.bet-area.active {
  @apply ring-2 ring-sicbo-gold shadow-sicbo-gold/50;
  transform: scale(1.02);
}

.bet-area:hover:not(.opacity-50) {
  @apply shadow-2xl;
}

.bet-content {
  @apply w-full;
}

.bet-name {
  @apply text-sm font-semibold mb-1 leading-tight;
}

.bet-odds {
  @apply text-xs text-gray-200;
}

.current-bet {
  @apply text-xs font-bold text-sicbo-gold mt-1 px-1 py-0.5 rounded;
  @apply bg-black/30;
}

.result-indicator {
  @apply absolute top-1 right-1;
}

.win-indicator {
  @apply flex items-center space-x-1 text-green-400 bg-green-900/50 rounded px-1 py-0.5;
}

.lose-indicator {
  @apply flex items-center text-red-400 bg-red-900/50 rounded px-1 py-0.5;
}

/* Responsive sizing */
@media (max-width: 768px) {
  .bet-area {
    @apply min-h-[50px] p-1.5 text-xs;
  }
  
  .bet-name {
    @apply text-xs;
  }
  
  .bet-odds {
    @apply text-xs;
  }
}

@media (max-width: 640px) {
  .bet-area {
    @apply min-h-[45px] p-1;
  }
  
  .bet-name {
    @apply text-xs leading-none;
  }
  
  .bet-odds {
    @apply text-xs;
  }
  
  .current-bet {
    @apply text-xs;
  }
}
</style>