<template>
  <div 
    v-if="gameStore.diceResult || gameStore.showRollModal" 
    class="result-container"
    :class="{ 'show': showResult }"
  >
    <div class="result-card">
      <!-- Betting Phase Content -->
      <div v-if="gameStore.showRollModal && !gameStore.diceResult" class="betting-phase">
        <div class="betting-header">
          <h3 class="betting-title">準備擲骰</h3>
          <div class="betting-info text-gray-300">
            {{ gameStore.hasActiveBets ? `已下注 ${gameStore.currentBets.length} 個投注` : '請先下注' }}
          </div>
        </div>
        
        <div class="betting-total" v-if="gameStore.hasActiveBets">
          <div class="text-lg text-gray-300">投注總額</div>
          <div class="text-3xl font-bold text-sicbo-gold">
            ${{ gameStore.totalBetAmount.toLocaleString() }}
          </div>
        </div>
        
        <div class="betting-actions">
          <button
            @click="rollDice"
            :disabled="!gameStore.canRoll"
            class="btn-primary text-xl px-10 py-4 w-full disabled:opacity-50 disabled:cursor-not-allowed"
          >
            {{ gameStore.isRolling ? '擲骰中...' : '擲骰子' }}
          </button>
          
          <button 
            @click="closeModal"
            class="btn-secondary w-full mt-3"
          >
            繼續投注
          </button>
        </div>
      </div>
      
      <!-- Result Header -->
      <div v-if="gameStore.diceResult" class="result-header">
        <h3 class="result-title">遊戲結果</h3>
        <div class="result-dice">
          {{ gameStore.diceResult.dice1 }} - {{ gameStore.diceResult.dice2 }} - {{ gameStore.diceResult.dice3 }}
        </div>
      </div>

      <!-- Quick Result Summary -->
      <div v-if="gameStore.diceResult" class="quick-summary">
        <div class="result-total">
          總點數：<span class="total-value">{{ gameStore.diceResult.total }}</span>
        </div>
        
        <div class="result-tags">
          <span class="tag" :class="getSizeClass()">
            {{ gameStore.diceResult.total >= 11 ? '大' : '小' }}
          </span>
          <span class="tag" :class="getParityClass()">
            {{ gameStore.diceResult.total % 2 === 0 ? '雙' : '單' }}
          </span>
          <span v-if="getTripleType()" class="tag triple">
            {{ getTripleType() }}
          </span>
        </div>
      </div>

      <!-- Win/Loss Summary -->
      <div v-if="gameStore.diceResult" class="win-loss-summary">
        <div class="summary-grid">
          <div class="summary-item">
            <div class="summary-label">投注總額</div>
            <div class="summary-value bet-amount">${{ gameStore.totalBetAmount.toLocaleString() }}</div>
          </div>
          
          <div class="summary-item">
            <div class="summary-label">總派彩</div>
            <div class="summary-value payout-amount">${{ gameStore.diceResult.total_payout.toLocaleString() }}</div>
          </div>
          
          <div class="summary-item">
            <div class="summary-label">淨損益</div>
            <div 
              class="summary-value profit-amount"
              :class="netProfit >= 0 ? 'profit' : 'loss'"
            >
              {{ netProfit >= 0 ? '+' : '' }}${{ netProfit.toLocaleString() }}
            </div>
          </div>
        </div>
      </div>

      <!-- Winning Bets Detail -->
      <div v-if="gameStore.diceResult && gameStore.diceResult.wins.length > 0" class="winning-bets">
        <h4 class="wins-title">中獎項目</h4>
        <div class="wins-list">
          <div 
            v-for="win in gameStore.diceResult.wins" 
            :key="`win-${win.bet_type}`"
            class="win-item"
          >
            <div class="win-info">
              <div class="win-type">{{ getBetTypeName(win.bet_type) }}</div>
              <div class="win-details">
                賠率 {{ getBetTypeOdds(win.bet_type) }}:1 • 派彩 ${{ win.payout.toLocaleString() }}
              </div>
            </div>
            <div class="win-icon">
              <svg class="w-5 h-5" fill="currentColor" viewBox="0 0 20 20">
                <path fill-rule="evenodd" d="M16.707 5.293a1 1 0 010 1.414l-8 8a1 1 0 01-1.414 0l-4-4a1 1 0 011.414-1.414L8 12.586l7.293-7.293a1 1 0 011.414 0z" clip-rule="evenodd" />
              </svg>
            </div>
          </div>
        </div>
      </div>

      <!-- No Wins Message -->
      <div v-else-if="gameStore.diceResult" class="no-wins">
        <div class="no-wins-icon">
          <svg class="w-8 h-8" fill="currentColor" viewBox="0 0 20 20">
            <path fill-rule="evenodd" d="M18 10a8 8 0 11-16 0 8 8 0 0116 0zm-7 4a1 1 0 11-2 0 1 1 0 012 0zm-1-9a1 1 0 00-1 1v4a1 1 0 102 0V6a1 1 0 00-1-1z" clip-rule="evenodd" />
          </svg>
        </div>
        <div class="no-wins-text">本局沒有中獎</div>
        <div class="no-wins-subtext">下一局繼續加油！</div>
      </div>

      <!-- Action Buttons -->
      <div v-if="gameStore.diceResult" class="result-actions">
        <button 
          @click="startNewRound"
          class="btn-primary"
        >
          開始新一輪
        </button>
        
        <button 
          @click="viewHistory"
          class="btn-secondary"
        >
          查看歷史
        </button>
      </div>
    </div>

    <!-- Celebration Animation -->
    <div v-if="netProfit > 0" class="celebration">
      <div class="confetti" v-for="i in 10" :key="i"></div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { useGameStore } from '@/stores/game'
import { BET_TYPES } from '@/utils/betTypes'

const gameStore = useGameStore()
const router = useRouter()
const showResult = ref(false)

const netProfit = computed(() => {
  if (!gameStore.diceResult) return 0
  return gameStore.diceResult.total_payout - gameStore.totalBetAmount
})

onMounted(() => {
  // Delay showing result for animation effect
  setTimeout(() => {
    showResult.value = true
  }, 500)
})

function getSizeClass() {
  if (!gameStore.diceResult) return ''
  return gameStore.diceResult.total >= 11 ? 'big' : 'small'
}

function getParityClass() {
  if (!gameStore.diceResult) return ''
  return gameStore.diceResult.total % 2 === 0 ? 'even' : 'odd'
}

function getTripleType() {
  if (!gameStore.diceResult) return null
  
  const { dice1, dice2, dice3 } = gameStore.diceResult
  
  if (dice1 === dice2 && dice2 === dice3) {
    return `圍${dice1}`
  }
  
  return null
}

function getBetTypeName(betType: string): string {
  const bt = BET_TYPES.find(bt => bt.code === betType)
  return bt ? bt.name : betType
}

function getBetTypeOdds(betType: string): number {
  const bt = BET_TYPES.find(bt => bt.code === betType)
  return bt ? bt.odds : 1
}

async function startNewRound() {
  await gameStore.startNewRound()
}

function viewHistory() {
  router.push('/history')
}

async function rollDice() {
  try {
    await gameStore.rollDice()
    gameStore.showRollModal = false
  } catch (error) {
    // Error is handled by the store and displayed in App.vue
  }
}

function closeModal() {
  gameStore.showRollModal = false
  showResult.value = false
}
</script>

<style scoped>
.result-container {
  @apply fixed inset-0 z-50 flex items-center justify-center p-4;
  @apply bg-black/70 backdrop-blur-sm;
  @apply opacity-0 transform scale-95 transition-all duration-500;
}

.result-container.show {
  @apply opacity-100 transform scale-100;
}

.result-card {
  @apply bg-gradient-to-br from-slate-800 to-slate-900;
  @apply border border-white/20 rounded-2xl p-6 max-w-lg w-full;
  @apply shadow-2xl ring-1 ring-white/10;
  max-height: 90vh;
  overflow-y: auto;
}

.result-header {
  @apply text-center mb-6;
}

.result-title {
  @apply text-2xl font-bold text-white mb-2;
}

.result-dice {
  @apply text-3xl font-black text-sicbo-gold;
  font-family: 'Courier New', monospace;
}

.quick-summary {
  @apply text-center mb-6 pb-6 border-b border-white/10;
}

.result-total {
  @apply text-xl text-white mb-4;
}

.total-value {
  @apply text-3xl font-black text-sicbo-gold ml-2;
}

.result-tags {
  @apply flex justify-center space-x-3;
}

.tag {
  @apply px-4 py-2 rounded-full text-sm font-semibold;
}

.tag.big {
  @apply bg-red-600 text-white;
}

.tag.small {
  @apply bg-blue-600 text-white;
}

.tag.even {
  @apply bg-purple-600 text-white;
}

.tag.odd {
  @apply bg-green-600 text-white;
}

.tag.triple {
  @apply bg-sicbo-gold text-black font-bold;
}

.betting-phase {
  @apply text-center py-8;
}

.betting-header {
  @apply mb-6;
}

.betting-title {
  @apply text-2xl font-bold text-white mb-2;
}

.betting-info {
  @apply text-gray-300;
}

.betting-total {
  @apply mb-8;
}

.betting-actions {
  @apply px-4;
}

.win-loss-summary {
  @apply mb-6;
}

.summary-grid {
  @apply grid grid-cols-3 gap-4;
}

.summary-item {
  @apply text-center;
}

.summary-label {
  @apply text-sm text-gray-300 mb-1;
}

.summary-value {
  @apply text-lg font-bold;
}

.bet-amount {
  @apply text-sicbo-red;
}

.payout-amount {
  @apply text-sicbo-green;
}

.profit-amount.profit {
  @apply text-sicbo-green;
}

.profit-amount.loss {
  @apply text-sicbo-red;
}

.winning-bets {
  @apply mb-6;
}

.wins-title {
  @apply text-lg font-semibold text-white mb-3;
}

.wins-list {
  @apply space-y-2;
}

.win-item {
  @apply bg-green-900/30 border border-green-500/30 rounded-lg p-3;
  @apply flex justify-between items-center;
}

.win-info {
  @apply flex-1;
}

.win-type {
  @apply text-white font-semibold;
}

.win-details {
  @apply text-green-300 text-sm;
}

.win-icon {
  @apply text-green-400 ml-3;
}

.no-wins {
  @apply text-center mb-6 py-6;
}

.no-wins-icon {
  @apply text-gray-400 mb-2 flex justify-center;
}

.no-wins-text {
  @apply text-white font-semibold mb-1;
}

.no-wins-subtext {
  @apply text-gray-400 text-sm;
}

.result-actions {
  @apply flex space-x-3;
}

.result-actions button {
  @apply flex-1;
}

.celebration {
  @apply absolute inset-0 pointer-events-none overflow-hidden;
}

.confetti {
  @apply absolute w-2 h-2 bg-sicbo-gold rounded;
  animation: confetti-fall 3s linear infinite;
}

.confetti:nth-child(odd) {
  @apply bg-sicbo-green;
}

.confetti:nth-child(1) { left: 10%; animation-delay: 0s; }
.confetti:nth-child(2) { left: 20%; animation-delay: 0.3s; }
.confetti:nth-child(3) { left: 30%; animation-delay: 0.6s; }
.confetti:nth-child(4) { left: 40%; animation-delay: 0.9s; }
.confetti:nth-child(5) { left: 50%; animation-delay: 1.2s; }
.confetti:nth-child(6) { left: 60%; animation-delay: 1.5s; }
.confetti:nth-child(7) { left: 70%; animation-delay: 1.8s; }
.confetti:nth-child(8) { left: 80%; animation-delay: 2.1s; }
.confetti:nth-child(9) { left: 90%; animation-delay: 2.4s; }
.confetti:nth-child(10) { left: 95%; animation-delay: 2.7s; }

@keyframes confetti-fall {
  0% {
    transform: translateY(-100vh) rotate(0deg);
    opacity: 1;
  }
  100% {
    transform: translateY(100vh) rotate(720deg);
    opacity: 0;
  }
}

/* Mobile responsive */
@media (max-width: 768px) {
  .result-card {
    @apply p-4 mx-2;
  }
  
  .summary-grid {
    @apply grid-cols-1 gap-2;
  }
  
  .result-actions {
    @apply flex-col space-y-2 space-x-0;
  }
  
  .result-dice {
    @apply text-2xl;
  }
  
  .total-value {
    @apply text-2xl;
  }
}

/* Custom scrollbar for result card */
.result-card {
  scrollbar-width: thin;
  scrollbar-color: rgba(255, 255, 255, 0.3) transparent;
}

.result-card::-webkit-scrollbar {
  width: 6px;
}

.result-card::-webkit-scrollbar-track {
  @apply bg-transparent;
}

.result-card::-webkit-scrollbar-thumb {
  @apply bg-white/30 rounded;
}

.result-card::-webkit-scrollbar-thumb:hover {
  @apply bg-white/40;
}
</style>