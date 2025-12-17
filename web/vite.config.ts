import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'

export default defineConfig({
  plugins: [react()],
  server: {
    host: '0.0.0.0',
    port: 3252,
    proxy: {
      '/api': {
        target: 'http://localhost:532', // 通过 SSH 隧道连接到服务器后端
        changeOrigin: true,
      },
    },
  },
})
