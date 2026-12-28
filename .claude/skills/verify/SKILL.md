---
name: verify
description: 驗證 snack-pos 的修改:打包前端、測試後端,並啟動真正的伺服器走一遍點餐流程。改了 backend、frontend 或 flow 之後、commit 之前使用;純文件變更不需要。
---

1. 在專案根目錄執行 `node scripts/verify.mjs`。資料庫放在暫存資料夾,不會碰到 `data/`。
2. 改到 `flow/` 時,另外執行 `node flow/scripts/build.mjs --check` 與 `node --test "flow/tests/*.test.mjs"`。
3. 針對這次改到的功能再實際試一次,並試著弄壞它:空白或超大的輸入、同一個動作送兩次、沒有權限的角色、操作到一半斷線。改到畫面就用瀏覽器看過。
4. 回報執行了什麼、看到什麼結果。沒有編譯或啟動成功就附上錯誤訊息。
