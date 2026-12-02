import { fileURLToPath, URL } from 'node:url'
import react from '@vitejs/plugin-react'
import { defineConfig, type Plugin } from 'vite'

// https://vite.dev/config/
// API porti back-echo-master/.env dagi HTTP_PORT (dev.sh API_PORT qilib beradi)
const apiProxy = { '/v1': `http://localhost:${process.env.API_PORT ?? '8090'}` }

// vite preview so'rovlarni yozib boradi: Telegram sahifani so'radimi-yo'qmi .dev-logs/app.log da ko'rinadi
const requestLog: Plugin = {
  name: 'safar-request-log',
  configurePreviewServer(server) {
    server.middlewares.use((req, res, next) => {
      res.on('finish', () => {
        if (req.url?.startsWith('/assets/')) return
        const ua = String(req.headers['user-agent'] ?? '').slice(0, 60)
        console.log(`${new Date().toISOString()} ${req.method} ${req.url} ${res.statusCode} ${ua}`)
      })
      next()
    })
  },
}

export default defineConfig({
  plugins: [react(), requestLog],
  resolve: {
    alias: {
      '@': fileURLToPath(new URL('./src', import.meta.url)),
    },
  },
  server: {
    // Telegram ichida test qilish uchun (ngrok / cloudflared tunnel orqali)
    host: true,
    port: 5173,
    allowedHosts: true,
    // API ham shu manzil orqali: telefon -> tunnel -> Vite -> localhost:API_PORT.
    // Shunda bitta tunnel yetadi va CORS kerak emas (VITE_API_URL=/v1).
    proxy: apiProxy,
  },
  // dev.sh odatda tayyor build'ni beradi (vite preview): Telegram'da tez va barqaror ochiladi
  preview: {
    host: true,
    port: 5173,
    allowedHosts: true,
    proxy: apiProxy,
  },
})
