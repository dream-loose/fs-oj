import { fileURLToPath, URL } from 'node:url'
import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'

export default defineConfig({
  plugins: [vue()],
  resolve: {
    alias: { '@': fileURLToPath(new URL('./src', import.meta.url)) }
  },
  server: {
    host: '127.0.0.1',
    port: 5173,
    proxy: {
      // 后端地址可用 OJ_API 覆盖，例如 OJ_API=http://127.0.0.1:18090 npm run dev
      // 本地后端未启动时前端仍可用 mock 数据（VITE_USE_MOCK=true）
      '/api': { target: process.env.OJ_API || 'http://127.0.0.1:8080', changeOrigin: true }
    }
  },
  build: {
    chunkSizeWarningLimit: 3000
  }
})
