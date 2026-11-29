// Mengatur server Vite dan meneruskan request API ke backend saat development.
import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'

// Satu target backend dipakai untuk healthcheck, login, dan signup lewat Vite proxy.
const backendTarget = process.env.VITE_API_PROXY_TARGET || 'http://localhost:8080'

export default defineConfig({
  plugins: [vue()],
  server: {
    host: '0.0.0.0',
    port: 5173,
    proxy: {
      '/api': backendTarget,
      '/login': backendTarget,
      '/signup': backendTarget,
    },
  },
})
