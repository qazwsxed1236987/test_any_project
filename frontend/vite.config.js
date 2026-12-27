import { fileURLToPath, URL } from 'node:url'
import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'

// 後端位址;若後端改用其他連接埠,可用環境變數 POS_API 覆蓋。
const apiTarget = process.env.POS_API || 'http://localhost:8080'

export default defineConfig({
  plugins: [vue()],
  server: {
    // 開發模式只開放本機。要讓平板連線請用正式模式的 HTTPS(start.ps1 -Lan)。
    port: 5173,
    proxy: {
      // 開發時把 /api 轉給 Go,瀏覽器看起來是同一個來源,不需要 CORS。
      // changeOrigin 要維持 false:後端靠 Host 與 Origin 一致來擋跨站請求。
      '/api': { target: apiTarget, changeOrigin: false },
    },
  },
  build: {
    // 打包結果直接放進 Go 專案,由 go:embed 嵌入執行檔
    outDir: fileURLToPath(new URL('../backend/internal/web/dist', import.meta.url)),
    emptyOutDir: true,
  },
})
