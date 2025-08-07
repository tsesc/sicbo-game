<template>
  <div id="app" class="min-h-screen">
    <!-- Navigation Header -->
    <nav class="bg-black/20 backdrop-blur-sm border-b border-white/10">
      <div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
        <div class="flex justify-between h-16">
          <div class="flex items-center">
            <h1 class="text-2xl font-bold text-white text-shadow">
              🎲 骰寶遊戲
            </h1>
          </div>
          
          <div class="flex items-center space-x-4">
            <router-link 
              to="/" 
              class="px-4 py-2 rounded-lg transition-all duration-200"
              :class="$route.name === 'game' ? 'bg-sicbo-red text-white' : 'text-gray-300 hover:text-white hover:bg-white/10'"
            >
              遊戲
            </router-link>
            <router-link 
              to="/history" 
              class="px-4 py-2 rounded-lg transition-all duration-200"
              :class="$route.name === 'history' ? 'bg-sicbo-red text-white' : 'text-gray-300 hover:text-white hover:bg-white/10'"
            >
              歷史記錄
            </router-link>
          </div>
        </div>
      </div>
    </nav>

    <!-- Main Content -->
    <main class="flex-1">
      <router-view />
    </main>

    <!-- Error Toast -->
    <Transition
      enter-active-class="transition ease-out duration-300"
      enter-from-class="transform opacity-0 scale-95"
      enter-to-class="transform opacity-100 scale-100"
      leave-active-class="transition ease-in duration-200"
      leave-from-class="transform opacity-100 scale-100"
      leave-to-class="transform opacity-0 scale-95"
    >
      <div 
        v-if="error" 
        class="fixed top-4 right-4 z-50 max-w-sm w-full bg-red-600 text-white p-4 rounded-lg shadow-lg"
      >
        <div class="flex items-center justify-between">
          <div class="flex items-center">
            <svg class="w-5 h-5 mr-2" fill="currentColor" viewBox="0 0 20 20">
              <path fill-rule="evenodd" d="M18 10a8 8 0 11-16 0 8 8 0 0116 0zm-7 4a1 1 0 11-2 0 1 1 0 012 0zm-1-9a1 1 0 00-1 1v4a1 1 0 102 0V6a1 1 0 00-1-1z" clip-rule="evenodd" />
            </svg>
            <span class="text-sm font-medium">{{ error }}</span>
          </div>
          <button 
            @click="clearError"
            class="ml-2 text-white hover:text-gray-200"
          >
            <svg class="w-4 h-4" fill="currentColor" viewBox="0 0 20 20">
              <path fill-rule="evenodd" d="M4.293 4.293a1 1 0 011.414 0L10 8.586l4.293-4.293a1 1 0 111.414 1.414L11.414 10l4.293 4.293a1 1 0 01-1.414 1.414L10 11.414l-4.293 4.293a1 1 0 01-1.414-1.414L8.586 10 4.293 5.707a1 1 0 010-1.414z" clip-rule="evenodd" />
            </svg>
          </button>
        </div>
      </div>
    </Transition>

    <!-- Loading Overlay -->
    <div 
      v-if="isLoading" 
      class="fixed inset-0 bg-black/50 backdrop-blur-sm z-40 flex items-center justify-center"
    >
      <div class="card text-center">
        <div class="animate-spin rounded-full h-8 w-8 border-b-2 border-white mx-auto mb-4"></div>
        <p class="text-white">載入中...</p>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, watch } from 'vue'
import { useGameStore } from '@/stores/game'

const gameStore = useGameStore()

const error = computed(() => gameStore.error)
const isLoading = computed(() => gameStore.isLoading)

const clearError = () => {
  gameStore.error = ''
}

// Auto-clear error after 5 seconds
watch(error, (newError) => {
  if (newError) {
    setTimeout(() => {
      if (gameStore.error === newError) {
        clearError()
      }
    }, 5000)
  }
})
</script>

<style>
/* Global transitions */
.router-link-active {
  @apply bg-sicbo-red text-white;
}

/* Custom scrollbar */
::-webkit-scrollbar {
  width: 8px;
}

::-webkit-scrollbar-track {
  @apply bg-slate-800;
}

::-webkit-scrollbar-thumb {
  @apply bg-slate-600 rounded;
}

::-webkit-scrollbar-thumb:hover {
  @apply bg-slate-500;
}
</style>