<template>
  <div class="container mx-auto px-4 py-6 max-w-7xl">
    <!-- Player Login/Status -->
    <div v-if="!gameStore.currentGame" class="max-w-md mx-auto">
      <div class="card text-center">
        <h2 class="text-2xl font-bold mb-4 text-white">開始遊戲</h2>
        <form @submit.prevent="startGame" class="space-y-4">
          <div>
            <label for="username" class="block text-sm font-medium text-gray-300 mb-2">
              玩家名稱
            </label>
            <input
              id="username"
              v-model="username"
              type="text"
              required
              class="w-full px-3 py-2 bg-white/10 border border-white/20 rounded-lg focus:outline-none focus:ring-2 focus:ring-sicbo-red text-white placeholder-gray-400"
              placeholder="輸入您的名稱"
              :disabled="gameStore.isLoading"
            />
          </div>
          <button
            type="submit"
            :disabled="gameStore.isLoading || !username.trim()"
            class="w-full btn-primary disabled:opacity-50 disabled:cursor-not-allowed"
          >
            {{ gameStore.isLoading ? '載入中...' : '開始遊戲' }}
          </button>
        </form>
      </div>
    </div>

    <!-- Game Interface -->
    <div v-else class="space-y-6">
      <!-- Player Info Bar -->
      <div class="card">
        <div class="flex justify-between items-center">
          <div class="flex items-center space-x-4">
            <h2 class="text-xl font-semibold text-white">
              玩家：{{ gameStore.playerName }}
            </h2>
            <div class="text-lg font-bold text-sicbo-gold">
              餘額：${{ gameStore.playerBalance.toLocaleString() }}
            </div>
          </div>
          
          <div class="flex items-center space-x-2">
            <div class="text-sm text-gray-300">
              投注總額：${{ gameStore.totalBetAmount.toLocaleString() }}
            </div>
            <button 
              @click="gameStore.resetGame"
              class="btn-secondary text-sm"
            >
              離開遊戲
            </button>
          </div>
        </div>
      </div>

      <!-- Game Result Display -->
      <GameResult v-if="gameStore.diceResult" />

      <!-- Dice Display -->
      <DiceDisplay />

      <!-- Betting Table -->
      <BettingTable />

      <!-- Control Panel -->
      <div class="card">
        <div class="flex justify-between items-center">
          <div class="flex space-x-4">
            <button
              @click="gameStore.clearBets"
              :disabled="!gameStore.hasActiveBets || gameStore.gameStatus !== 'betting'"
              class="btn-secondary disabled:opacity-50 disabled:cursor-not-allowed"
            >
              清除投注
            </button>
            
            <button
              @click="gameStore.startNewRound"
              v-if="gameStore.gameStatus === 'finished'"
              class="btn-success"
            >
              開始新一輪
            </button>
          </div>

          <div class="flex space-x-4 items-center">
            <div v-if="gameStore.hasActiveBets" class="text-sm text-gray-300">
              投注數量：{{ gameStore.currentBets.length }}
            </div>
            
            <button
              @click="rollDice"
              :disabled="!gameStore.canRoll"
              class="btn-primary text-lg px-8 py-3 disabled:opacity-50 disabled:cursor-not-allowed"
            >
              {{ gameStore.isRolling ? '擲骰中...' : '擲骰子' }}
            </button>
          </div>
        </div>
      </div>

      <!-- Current Bets Display -->
      <CurrentBets v-if="gameStore.hasActiveBets" />
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { useGameStore } from '@/stores/game'
import DiceDisplay from '@/components/game/DiceDisplay.vue'
import BettingTable from '@/components/game/BettingTable.vue'
import CurrentBets from '@/components/game/CurrentBets.vue'
import GameResult from '@/components/game/GameResult.vue'

const gameStore = useGameStore()
const username = ref('')

async function startGame() {
  if (!username.value.trim()) return
  
  try {
    await gameStore.startNewGame(username.value.trim())
  } catch (error) {
    // Error is handled by the store and displayed in App.vue
  }
}

async function rollDice() {
  try {
    await gameStore.rollDice()
  } catch (error) {
    // Error is handled by the store and displayed in App.vue
  }
}
</script>