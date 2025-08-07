import { createApp } from 'vue'
import { createPinia } from 'pinia'
import { createRouter, createWebHistory } from 'vue-router'
import './assets/styles/main.css'
import App from './App.vue'

// Import views
import GameView from './views/GameView.vue'
import HistoryView from './views/HistoryView.vue'

// Router configuration
const router = createRouter({
  history: createWebHistory(),
  routes: [
    {
      path: '/',
      name: 'game',
      component: GameView,
    },
    {
      path: '/history',
      name: 'history', 
      component: HistoryView,
    },
  ],
})

// Create app
const app = createApp(App)

// Install plugins
app.use(createPinia())
app.use(router)

// Mount app
app.mount('#app')