# flow:全域工作流程

讓所有專案不論在本機或雲端都走同一套流程。目前在 snack-pos 試驗,穩定後可整個資料夾搬到獨立的 repo。

| 內容 | 位置 | 怎麼生效 |
|---|---|---|
| 全域規則 | `rules/global.md` | 雲端:環境的啟動腳本;本機:`~/.claude/CLAUDE.md` |
| 五個角色 | `skills/` | 安裝或啟用 `flow` 外掛 |
| 危險指令把關 | `hooks/` | 同上 |

規則文字和外掛分開,是因為外掛不會載入 `CLAUDE.md`。

## 修改規則

1. 改 `rules/global.md`,並調高 `.claude-plugin/plugin.json` 的 `version`。
2. 執行 `node flow/scripts/build.mjs`,重新產生 `dist/cloud-setup.sh`。
3. 執行 `node --test flow/tests/`。
4. 合併後,把 `dist/cloud-setup.sh` 更新到雲端環境的啟動腳本。

## 把關規則

| 動作 | 結果 |
|---|---|
| 強制推送、直接推主分支、刪除遠端分支或 repo | 擋下 |
| 合併 PR、合併到主分支、發布版本、改憑證 | 詢問 |
| `reset --hard`、`clean -f`、`checkout .`、`branch -D`、`stash drop` | 詢問 |
| 推送目標是變數,無法判斷 | 詢問 |
| 檢查程式本身出錯 | 擋下 |

需要 Node.js;沒有 Node 時,所有 shell 指令都會被擋下。

這是護欄,不是安全邊界。寫在腳本檔裡的 git 指令看不到,最後一關仍要靠 GitHub 分支保護。

## 本機試用,不影響全域設定

```
claude --plugin-dir ./flow
```
