<template>
  <div class="card">
    <h3 class="text-xl font-bold mb-4 text-white text-center">投注區域</h3>
    
    <!-- Bet Amount Selection -->
    <div class="mb-6">
      <div class="flex justify-center items-center space-x-2 mb-2">
        <span class="text-sm text-gray-300">投注金額：</span>
        <div class="flex space-x-2">
          <button
            v-for="amount in betAmounts"
            :key="amount"
            @click="selectedBetAmount = amount"
            class="px-3 py-1 rounded text-sm transition-all duration-200"
            :class="selectedBetAmount === amount ? 'bg-sicbo-red text-white' : 'bg-white/10 text-gray-300 hover:bg-white/20'"
          >
            ${{ amount }}
          </button>
        </div>
      </div>
      
      <!-- Custom Amount Input -->
      <div class="flex justify-center items-center space-x-2">
        <span class="text-sm text-gray-300">自訂：</span>
        <input
          v-model.number="customBetAmount"
          @input="selectedBetAmount = customBetAmount"
          type="number"
          min="10"
          max="10000"
          step="10"
          class="w-24 px-2 py-1 bg-white/10 border border-white/20 rounded text-white text-sm focus:outline-none focus:ring-2 focus:ring-sicbo-red"
          placeholder="10-10000"
        />
      </div>
    </div>

    <!-- Main Betting Sections -->
    <div class="space-y-8 max-w-6xl mx-auto">
      <!-- Primary Bets Section (大小單雙) -->
      <div class="bg-white/5 rounded-lg p-4">
        <h4 class="text-lg font-semibold mb-4 text-white text-center">基本投注</h4>
        <div class="grid grid-cols-4 gap-4">
          <!-- Size and Parity Bets in one row -->
          <BetArea 
            v-for="bet in [...sizeBets, ...parityBets]" 
            :key="bet.code"
            :bet-type="bet"
            :bet-amount="selectedBetAmount"
            @place-bet="placeBet"
          />
        </div>
      </div>

      <!-- Sum Bets Section (點數總和) -->
      <div class="bg-white/5 rounded-lg p-4">
        <h4 class="text-lg font-semibold mb-4 text-white text-center">點數總和</h4>
        <div class="grid grid-cols-8 gap-2">
          <BetArea 
            v-for="bet in sumBets" 
            :key="bet.code"
            :bet-type="bet"
            :bet-amount="selectedBetAmount"
            @place-bet="placeBet"
          />
        </div>
      </div>

      <!-- Dice Pattern Bets Section -->
      <div class="grid grid-cols-1 lg:grid-cols-2 gap-6">
        <!-- Single Dice Bets (單骰) -->
        <div class="bg-white/5 rounded-lg p-4">
          <h4 class="text-lg font-semibold mb-4 text-white text-center">單骰投注</h4>
          <div class="grid grid-cols-6 gap-2">
            <BetArea 
              v-for="bet in singleBets" 
              :key="bet.code"
              :bet-type="bet"
              :bet-amount="selectedBetAmount"
              @place-bet="placeBet"
            />
          </div>
        </div>

        <!-- Double Dice Bets (雙骰) -->
        <div class="bg-white/5 rounded-lg p-4">
          <h4 class="text-lg font-semibold mb-4 text-white text-center">雙骰投注</h4>
          <div class="grid grid-cols-5 gap-2">
            <BetArea 
              v-for="bet in doubleBets" 
              :key="bet.code"
              :bet-type="bet"
              :bet-amount="selectedBetAmount"
              @place-bet="placeBet"
            />
          </div>
        </div>
      </div>

      <!-- Special Bets Section -->
      <div class="grid grid-cols-1 lg:grid-cols-2 gap-6">
        <!-- Triple Dice Bets (圍骰) -->
        <div class="bg-white/5 rounded-lg p-4">
          <h4 class="text-lg font-semibold mb-4 text-white text-center">圍骰投注</h4>
          <div class="grid grid-cols-3 gap-2">
            <BetArea 
              v-for="bet in [...tripleBets, ...anyTripleBets]" 
              :key="bet.code"
              :bet-type="bet"
              :bet-amount="selectedBetAmount"
              @place-bet="placeBet"
            />
          </div>
        </div>

        <!-- Combination Bets (組合) -->
        <div class="bg-white/5 rounded-lg p-4">
          <h4 class="text-lg font-semibold mb-4 text-white text-center">組合投注</h4>
          <div class="grid grid-cols-5 gap-2">
            <BetArea 
              v-for="bet in combinationBets" 
              :key="bet.code"
              :bet-type="bet"
              :bet-amount="selectedBetAmount"
              @place-bet="placeBet"
            />
          </div>
        </div>
      </div>
    </div>

    <!-- Bet Instructions -->
    <div class="mt-6 text-center text-sm text-gray-400">
      <p>點擊投注區域進行下注 • 最小投注 $10 • 最大投注 $10,000</p>
      <p>賠率顯示為「倍數:1」格式</p>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed } from 'vue'
import { useGameStore } from '@/stores/game'
import { BET_TYPES, getBetTypesByCategory, type BetTypeConfig } from '@/utils/betTypes'
import BetArea from './BetArea.vue'

const gameStore = useGameStore()

// Bet amounts
const betAmounts = [10, 50, 100, 500, 1000]
const selectedBetAmount = ref(100)
const customBetAmount = ref(100)

// Group bet types by category
const sizeBets = computed(() => getBetTypesByCategory('size'))
const parityBets = computed(() => getBetTypesByCategory('parity'))
const sumBets = computed(() => getBetTypesByCategory('sum'))
const singleBets = computed(() => getBetTypesByCategory('single'))
const doubleBets = computed(() => getBetTypesByCategory('double'))
const tripleBets = computed(() => getBetTypesByCategory('triple').filter(bet => bet.code !== 'ANY_TRIPLE'))
const anyTripleBets = computed(() => getBetTypesByCategory('triple').filter(bet => bet.code === 'ANY_TRIPLE'))
const combinationBets = computed(() => getBetTypesByCategory('combination'))

async function placeBet(betType: BetTypeConfig) {
  if (!gameStore.canPlaceBet) {
    return
  }

  try {
    // Validate bet amount
    if (selectedBetAmount.value < 10 || selectedBetAmount.value > 10000) {
      gameStore.error = '投注金額必須在 $10 到 $10,000 之間'
      return
    }

    // Check if player has sufficient balance
    if (gameStore.totalBetAmount + selectedBetAmount.value > gameStore.playerBalance) {
      gameStore.error = '餘額不足'
      return
    }

    // Place the bet
    await gameStore.placeBet(
      betType.code, 
      betType.code.includes('SUM_') ? betType.code.split('_')[1] : betType.name,
      selectedBetAmount.value
    )

  } catch (error) {
    // Error is handled by the store
    console.error('Place bet error:', error)
  }
}
</script>

<style scoped>
/* Custom styling for betting sections */
.space-y-8 > div {
  margin-bottom: 2rem;
}

/* Responsive adjustments */
@media (max-width: 1024px) {
  .grid.grid-cols-8 {
    grid-template-columns: repeat(6, 1fr);
  }
  
  .grid.grid-cols-6 {
    grid-template-columns: repeat(4, 1fr);
  }
  
  .grid.grid-cols-5 {
    grid-template-columns: repeat(4, 1fr);
  }
}

@media (max-width: 768px) {
  .grid.grid-cols-8 {
    grid-template-columns: repeat(4, 1fr);
  }
  
  .grid.grid-cols-6 {
    grid-template-columns: repeat(3, 1fr);
  }
  
  .grid.grid-cols-5 {
    grid-template-columns: repeat(3, 1fr);
  }
  
  .grid.grid-cols-4 {
    grid-template-columns: repeat(2, 1fr);
  }
  
  .grid.grid-cols-3 {
    grid-template-columns: repeat(2, 1fr);
  }
}

@media (max-width: 640px) {
  .grid.grid-cols-8,
  .grid.grid-cols-6,
  .grid.grid-cols-5,
  .grid.grid-cols-4,
  .grid.grid-cols-3 {
    grid-template-columns: repeat(2, 1fr);
  }
}
</style>