/** @type {import('tailwindcss').Config} */
export default {
  content: [
    "./index.html",
    "./src/**/*.{vue,js,ts,jsx,tsx}",
  ],
  theme: {
    extend: {
      colors: {
        'sicbo-red': '#dc2626',
        'sicbo-green': '#16a34a',
        'sicbo-gold': '#ca8a04',
        'sicbo-blue': '#2563eb',
      },
      animation: {
        'dice-roll': 'diceRoll 2s ease-in-out',
        'bounce-slow': 'bounce 1s infinite',
        'pulse-slow': 'pulse 2s infinite',
      },
      keyframes: {
        diceRoll: {
          '0%': { transform: 'rotate(0deg) scale(1)' },
          '25%': { transform: 'rotate(90deg) scale(1.1)' },
          '50%': { transform: 'rotate(180deg) scale(1.2)' },
          '75%': { transform: 'rotate(270deg) scale(1.1)' },
          '100%': { transform: 'rotate(360deg) scale(1)' },
        },
      },
      spacing: {
        '128': '32rem',
      },
    },
  },
  plugins: [],
}