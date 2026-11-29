// Mengatur server Vite dan meneruskan request API ke backend saat development.
import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'

// Satu target backend dipakai untuk healthcheck, login, dan signup lewat Vite proxy.
const backendTarget = process.env.VITE_API_PROXY_TARGET || 'http://localhost:8080'
// Semua prefix API diteruskan agar request ber-token mencapai backend Go, termasuk CRUD To-Do.
const backendApiPaths = [
  '/api',
  '/login',
  '/session',
  '/logout',
  '/signup',
  '/todos',
  '/pages',
  '/albums',
  '/user',
  '/notifications',
  '/trash',
  '/search',
  '/snippets',
  '/audit-logs',
  '/snippet-languages',
  '/admin',
  '/password',
  '/reset-password',
]

export default defineConfig({
  plugins: [vue()],
  server: {
    host: '0.0.0.0',
    port: 5173,
    // Susun proxy dari daftar prefix supaya API service baru dapat ditambahkan di satu tempat.
    proxy: Object.fromEntries(backendApiPaths.map((path) => [path, backendTarget])),
  },
})
