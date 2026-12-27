# snack-pos

小吃店點餐與銷售系統:Go 後端、Vue 3 前端、SQLite。用途是研究與學習 Go,註解用繁體中文,寫給初學者看。

這個專案同時是全域工作流程的試驗場,流程外掛放在 `flow/`(見 `flow/README.md`)。

動手前先看相關的原則:`docs/PRODUCT.md`(產品)、`docs/DESIGN.md`(畫面)、`docs/SECURITY.md`(威脅模型)。

## 驗證

- `node scripts/verify.mjs`:打包前端、測試後端,並實際啟動伺服器點一次餐。Windows 與 Linux 相同。
- 只改後端時,可先在 `backend/` 執行 `go test ./...`。
- `.ps1` 腳本只給 Windows 使用者操作,雲端不能用。

## 限制

- `data/` 與 `backups/` 有資料庫、備份金鑰與憑證私鑰:不提交、不上傳、不讀出內容。
- 資料庫結構只能新增 `backend/internal/store/sqlite/migrations/` 的下一號檔案,不改舊檔。
- `learn/exercises/` 是刻意留白的練習題,測試失敗是正常的,不要代為作答。
- `backend/internal/web/dist/` 是打包產物,只追蹤 `placeholder.txt`。
- `.ps1` 檔案要保留 UTF-8 BOM,否則 Windows PowerShell 會把中文讀成亂碼。
