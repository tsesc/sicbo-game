<template>
  <div class="container mx-auto px-4 py-6 max-w-7xl">
    <div class="card">
      <h2 class="text-2xl font-bold mb-6 text-white">遊戲歷史</h2>
      
      <!-- Controls -->
      <div class="flex justify-between items-center mb-6">
        <div class="flex items-center space-x-4">
          <div class="text-sm text-gray-300" v-if="gameStore.playerName">
            玩家：{{ gameStore.playerName }}
          </div>
        </div>
        
        <div class="flex space-x-2">
          <select 
            v-model="selectedLimit" 
            @change="loadHistory"
            class="px-3 py-2 bg-white/10 border border-white/20 rounded-lg focus:outline-none focus:ring-2 focus:ring-sicbo-red text-white"
          >
            <option value="10">顯示 10 筆</option>
            <option value="20">顯示 20 筆</option>
            <option value="50">顯示 50 筆</option>
          </select>
          
          <button 
            @click="loadHistory" 
            :disabled="gameStore.isLoading || !gameStore.playerName"
            class="btn-primary disabled:opacity-50 disabled:cursor-not-allowed"
          >
            {{ gameStore.isLoading ? '載入中...' : '重新載入' }}
          </button>
        </div>
      </div>

      <!-- No Player Message -->
      <div v-if="!gameStore.playerName" class="text-center py-8">
        <div class="text-gray-400 mb-4">
          <svg class="w-16 h-16 mx-auto mb-4" fill="currentColor" viewBox="0 0 20 20">
            <path fill-rule="evenodd" d="M18 10a8 8 0 11-16 0 8 8 0 0116 0zm-7-4a1 1 0 11-2 0 1 1 0 012 0zM9 9a1 1 0 000 2v3a1 1 0 001 1h1a1 1 0 100-2v-3a1 1 0 00-1-1H9z" clip-rule="evenodd" />
          </svg>
          請先開始一局遊戲來查看歷史記錄
        </div>
        <router-link to="/" class="btn-primary">
          開始遊戲
        </router-link>
      </div>

      <!-- Loading State -->
      <div v-else-if="gameStore.isLoading" class="text-center py-8">
        <div class="animate-spin rounded-full h-8 w-8 border-b-2 border-white mx-auto mb-4"></div>
        <p class="text-gray-400">載入歷史記錄中...</p>
      </div>

      <!-- Empty State -->
      <div v-else-if="gameStore.gameHistory.length === 0" class="text-center py-8">
        <div class="text-gray-400 mb-4">
          <svg class="w-16 h-16 mx-auto mb-4" fill="currentColor" viewBox="0 0 20 20">
            <path fill-rule="evenodd" d="M4 4a2 2 0 00-2 2v8a2 2 0 002 2h12a2 2 0 002-2V6a2 2 0 00-2-2H4zm0 2v8h12V6H4z" clip-rule="evenodd" />
          </svg>
          暫無遊戲記錄
        </div>
        <router-link to="/" class="btn-primary">
          開始第一局遊戲
        </router-link>
      </div>

      <!-- History List -->
      <div v-else class="space-y-4">
        <div 
          v-for="(game, index) in gameStore.gameHistory" 
          :key="game.game_id"
          class="bg-white/5 border border-white/10 rounded-lg p-4 hover:bg-white/10 transition-all duration-200"
        >
          <!-- Game Header -->
          <div class="flex justify-between items-center mb-3">
            <div class="flex items-center space-x-4">
              <div class="text-sm text-gray-400">
                第 {{ gameStore.gameHistory.length - index }} 局
              </div>
              <div class="text-sm text-gray-400">
                {{ formatDate(game.created_at) }}
              </div>
            </div>
            
            <div class="flex items-center space-x-4">
              <div class="text-sm">
                投注：<span class="text-sicbo-red font-semibold">${{ game.total_bet.toLocaleString() }}</span>
              </div>
              <div class="text-sm">
                派彩：<span class="text-sicbo-green font-semibold">${{ game.total_payout.toLocaleString() }}</span>
              </div>
              <div class="text-sm">
                損益：
                <span 
                  :class="game.total_payout - game.total_bet >= 0 ? 'text-sicbo-green' : 'text-sicbo-red'"
                  class="font-semibold"
                >
                  {{ game.total_payout - game.total_bet >= 0 ? '+' : '' }}${{ (game.total_payout - game.total_bet).toLocaleString() }}
                </span>
              </div>
            </div>
          </div>

          <!-- Bets Details -->
          <div v-if="game.bets.length > 0" class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-2">
            <div 
              v-for="bet in game.bets" 
              :key="`${game.game_id}-${bet.bet_type}-${bet.bet_value}`"
              class="bg-white/5 rounded p-2 text-sm"
              :class="bet.is_win ? 'border border-green-500/50' : 'border border-transparent'"
            >
              <div class="flex justify-between items-center">
                <div class="font-medium">{{ bet.bet_type }}</div>
                <div class="flex items-center space-x-1">
                  <span v-if="bet.is_win" class="text-green-400">✓</span>
                  <span v-else class="text-red-400">✗</span>
                </div>
              </div>
              <div class="text-gray-400 text-xs">
                投注：${{ bet.amount.toLocaleString() }}
                <span v-if="bet.payout > 0"> → 派彩：${{ bet.payout.toLocaleString() }}</span>
              </div>
            </div>
          </div>

          <!-- Expandable Game Details -->
          <button 
            @click="toggleGameDetails(game.game_id)"
            class="w-full text-center text-sm text-gray-400 hover:text-white mt-2 transition-colors"
          >
            {{ expandedGames.includes(game.game_id) ? '收起詳情' : '查看詳情' }}
          </button>

          <div v-if="expandedGames.includes(game.game_id)" class="mt-3 pt-3 border-t border-white/10">
            <div class="text-sm text-gray-300 space-y-1">
              <div><strong>遊戲ID：</strong>{{ game.game_id }}</div>
              <div><strong>狀態：</strong>{{ getStatusText(game.status) }}</div>
              <div><strong>投注項目數：</strong>{{ game.bets.length }}</div>
              <div><strong>中獎項目數：</strong>{{ game.bets.filter(b => b.is_win).length }}</div>
            </div>
          </div>
        </div>
      </div>

      <!-- Load More Button -->
      <div v-if="gameStore.gameHistory.length >= selectedLimit" class="text-center mt-6">
        <button 
          @click="loadMoreHistory"
          :disabled="gameStore.isLoading"
          class="btn-secondary disabled:opacity-50 disabled:cursor-not-allowed"
        >
          載入更多記錄
        </button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useGameStore } from '@/stores/game'

const gameStore = useGameStore()
const selectedLimit = ref(10)
const expandedGames = ref<string[]>([])

onMounted(() => {
  if (gameStore.playerName) {
    loadHistory()
  }
})

async function loadHistory() {
  if (!gameStore.playerName) return
  
  try {
    await gameStore.loadGameHistory(selectedLimit.value)
  } catch (error) {
    // Error handled by store
  }
}

async function loadMoreHistory() {
  selectedLimit.value += 10
  await loadHistory()
}

function toggleGameDetails(gameId: string) {
  const index = expandedGames.value.indexOf(gameId)
  if (index > -1) {
    expandedGames.value.splice(index, 1)
  } else {
    expandedGames.value.push(gameId)
  }
}

function formatDate(dateString: string): string {
  const date = new Date(dateString)
  return date.toLocaleString('zh-TW', {
    year: 'numeric',
    month: '2-digit',
    day: '2-digit',
    hour: '2-digit',
    minute: '2-digit',
  })
}

function getStatusText(status: string): string {
  const statusMap: Record<string, string> = {
    betting: '投注中',
    rolling: '擲骰中',
    finished: '已完成',
    cancelled: '已取消'
  }
  return statusMap[status] || status
}
</script>