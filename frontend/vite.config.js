// Mengatur server Vite dan meneruskan request API ke backend saat development.
import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'

// Satu target backend dipakai untuk healthcheck, login, dan signup lewat Vite proxy.
const backendTarget = process.env.VITE_API_PROXY_TARGET || 'http://localhost:8080'
// Semua prefix API diteruskan agar request ber-token mencapai backend Go, termasuk CRUD To-Do.
const backendApiPaths = [
  '/api',
  '/apps/minesweeper',
  '/login',
  '/session',
  '/logout',
  '/sessions',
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

// /login dan /signup juga merupakan URL halaman Vue. Arahkan navigasi
// browser ke HTML dan tetap teruskan request API, termasuk POST, ke Go.
function bypassAuthNavigation(req) {
  const path = req.url?.split('?', 1)[0]
  if (
    (req.method === 'GET' || req.method === 'HEAD') &&
    (path === '/login' || path === '/signup') &&
    req.headers.accept?.includes('text/html')
  ) {
    return '/index.html'
  }
}

const authPagePaths = new Set(['/login', '/signup'])

export default defineConfig({
  plugins: [vue()],
  server: {
    host: '0.0.0.0',
    port: 5173,
    // Domain HTTPS diteruskan oleh reverse proxy.
    allowedHosts: ['yukiii-kevinside.com', ...(process.env.EDGE_VITE_HOSTS || '').split(',').filter(Boolean)],
    // Pertahankan Host browser pada semua request agar login dan pembacaan sesi memilih cookie yang sama.
    // Sintaks target string Vite memakai changeOrigin: true, sehingga Host berubah menjadi alamat backend.
    proxy: {
      ...Object.fromEntries(['/apps/capsah-banting', '/ws/capsah-banting', '/api/capsah-banting'].map(path => [
        path, { target: process.env.CAPSAH_URL || 'http://127.0.0.1:8011', ws: path.startsWith('/ws/') },
      ])),
      ...Object.fromEntries(backendApiPaths.map((path) => [
        path,
        {
          target: backendTarget,
          changeOrigin: false,
          ...(authPagePaths.has(path) ? { bypass: bypassAuthNavigation } : {}),
        },
      ])),
    },
  },
})
