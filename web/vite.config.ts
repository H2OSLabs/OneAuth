import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'
import path from 'path'

// https://vite.dev/config/
export default defineConfig({
  plugins: [react()],
  resolve: {
    alias: {
      '@': path.resolve(__dirname, './src'),
    },
  },
  build: {
    outDir: '../cmd/one-auth/embed/dist',  // 输出到 OneAuth embed 目录
    emptyOutDir: true,
  },
  server: {
    port: 5173,
    proxy: {
      // v2.0 代理架构: 所有 API 请求通过 OneAuth Backend
      '/api': {
        target: 'http://localhost:8080',
        changeOrigin: true,
        secure: false,
        cookieDomainRewrite: 'localhost',
        cookiePathRewrite: '/',
      },
      // OIDC Discovery
      '/.well-known': {
        target: 'http://localhost:8080',
        changeOrigin: true,
        secure: false,
      },
    },
  },
})
