<template>
  <div class="card">
    <h3 class="text-xl font-bold mb-4 text-white text-center">骰子結果</h3>
    
    <div class="dice-container">
      <!-- Dice Animation Area -->
      <div class="dice-area">
        <div 
          v-for="(dice, index) in diceValues" 
          :key="`dice-${index}`"
          class="dice"
          :class="{
            'rolling': gameStore.isRolling,
            'result': !gameStore.isRolling && gameStore.diceResult
          }"
        >
          <div class="dice-face" :data-value="dice">
            <div v-for="dot in getDots(dice)" :key="dot" class="dice-dot" :class="`dot-${dot}`"></div>
          </div>
        </div>
      </div>

      <!-- Result Summary -->
      <div v-if="gameStore.diceResult && !gameStore.isRolling" class="result-summary">
        <div class="total-sum">
          總點數：<span class="sum-value">{{ gameStore.diceResult.total }}</span>
        </div>
        
        <div class="result-properties">
          <span class="property-tag" :class="getSizeClass()">
            {{ gameStore.diceResult.total >= 11 ? '大' : '小' }}
          </span>
          <span class="property-tag" :class="getParityClass()">
            {{ gameStore.diceResult.total % 2 === 0 ? '雙' : '單' }}
          </span>
          <span v-if="getTripleType()" class="property-tag triple">
            {{ getTripleType() }}
          </span>
        </div>
      </div>

      <!-- Rolling Status -->
      <div v-else-if="gameStore.isRolling" class="rolling-status">
        <div class="rolling-text">
          <span class="animate-pulse">擲骰中...</span>
        </div>
        <div class="rolling-progress">
          <div class="progress-bar"></div>
        </div>
      </div>

      <!-- Initial State -->
      <div v-else class="initial-status">
        <p class="text-gray-400 text-center">點擊「擲骰子」開始遊戲</p>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useGameStore } from '@/stores/game'

const gameStore = useGameStore()

// Dice values for display
const diceValues = ref([1, 2, 3])

// Watch for dice result changes
watch(
  () => gameStore.diceResult,
  (result) => {
    if (result) {
      // Add a small delay to show the final result
      setTimeout(() => {
        diceValues.value = [result.dice1, result.dice2, result.dice3]
      }, 100)
    }
  },
  { immediate: true }
)

// Watch for rolling state to animate dice
watch(
  () => gameStore.isRolling,
  (isRolling) => {
    if (isRolling) {
      animateDice()
    }
  }
)

function animateDice() {
  const interval = setInterval(() => {
    if (!gameStore.isRolling) {
      clearInterval(interval)
      return
    }
    
    diceValues.value = [
      Math.floor(Math.random() * 6) + 1,
      Math.floor(Math.random() * 6) + 1,
      Math.floor(Math.random() * 6) + 1
    ]
  }, 100)
}

function getDots(value: number): number[] {
  const dotPatterns: Record<number, number[]> = {
    1: [5],
    2: [1, 9],
    3: [1, 5, 9],
    4: [1, 3, 7, 9],
    5: [1, 3, 5, 7, 9],
    6: [1, 3, 4, 6, 7, 9]
  }
  return dotPatterns[value] || []
}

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
</script>

<style scoped>
.dice-container {
  @apply max-w-2xl mx-auto;
}

.dice-area {
  @apply flex justify-center items-center space-x-6 mb-6;
}

.dice {
  @apply w-20 h-20 bg-white rounded-xl shadow-lg transition-all duration-300;
  @apply flex items-center justify-center;
  transform-style: preserve-3d;
}

.dice.rolling {
  @apply animate-bounce;
  animation-duration: 0.3s;
  animation-iteration-count: infinite;
}

.dice.result {
  @apply transform scale-110 shadow-2xl;
  @apply ring-2 ring-sicbo-gold;
}

.dice-face {
  @apply w-full h-full relative bg-white rounded-xl;
  @apply grid grid-cols-3 grid-rows-3 gap-1 p-2;
}

.dice-dot {
  @apply w-3 h-3 bg-gray-800 rounded-full;
  @apply opacity-0;
}

/* Dice dot positions */
.dot-1 { grid-area: 1 / 1; @apply opacity-100; }
.dot-2 { grid-area: 1 / 2; @apply opacity-100; }
.dot-3 { grid-area: 1 / 3; @apply opacity-100; }
.dot-4 { grid-area: 2 / 1; @apply opacity-100; }
.dot-5 { grid-area: 2 / 2; @apply opacity-100; }
.dot-6 { grid-area: 2 / 3; @apply opacity-100; }
.dot-7 { grid-area: 3 / 1; @apply opacity-100; }
.dot-8 { grid-area: 3 / 2; @apply opacity-100; }
.dot-9 { grid-area: 3 / 3; @apply opacity-100; }

.result-summary {
  @apply text-center space-y-4;
}

.total-sum {
  @apply text-2xl font-bold text-white;
}

.sum-value {
  @apply text-3xl text-sicbo-gold font-black;
}

.result-properties {
  @apply flex justify-center items-center space-x-4;
}

.property-tag {
  @apply px-4 py-2 rounded-full text-sm font-semibold;
}

.property-tag.big {
  @apply bg-red-600 text-white;
}

.property-tag.small {
  @apply bg-blue-600 text-white;
}

.property-tag.even {
  @apply bg-purple-600 text-white;
}

.property-tag.odd {
  @apply bg-green-600 text-white;
}

.property-tag.triple {
  @apply bg-sicbo-gold text-black font-bold;
}

.rolling-status {
  @apply text-center space-y-4;
}

.rolling-text {
  @apply text-xl font-semibold text-white;
}

.rolling-progress {
  @apply w-full bg-white/20 rounded-full h-2 overflow-hidden;
}

.progress-bar {
  @apply h-full bg-sicbo-red rounded-full;
  animation: progress 2s ease-in-out infinite;
}

.initial-status {
  @apply py-8;
}

@keyframes progress {
  0%, 100% { width: 0%; }
  50% { width: 100%; }
}

/* Mobile responsive */
@media (max-width: 768px) {
  .dice {
    @apply w-16 h-16;
  }
  
  .dice-dot {
    @apply w-2 h-2;
  }
  
  .dice-area {
    @apply space-x-4;
  }
  
  .result-properties {
    @apply flex-wrap gap-2;
  }
  
  .property-tag {
    @apply px-3 py-1 text-xs;
  }
}

@media (max-width: 640px) {
  .dice {
    @apply w-14 h-14;
  }
  
  .dice-dot {
    @apply w-1.5 h-1.5;
  }
  
  .dice-area {
    @apply space-x-3;
  }
  
  .sum-value {
    @apply text-2xl;
  }
}
</style>