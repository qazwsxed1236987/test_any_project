# flow:全域工作流程

讓所有專案不論在本機或雲端都走同一套流程。目前在 snack-pos 試驗,穩定後可整個資料夾搬到獨立的 repo。

| 內容 | 位置 | 怎麼生效 |
|---|---|---|
| 全域規則 | `rules/global.md` | 雲端:環境的啟動腳本;本機:`~/.claude/CLAUDE.md` |
| 規劃、審查、驗收的 Skill | `skills/` | 安裝或啟用 `flow` 外掛 |
| 危險指令把關 | `hooks/` | 同上 |
| 自動核准 | `scripts/approve.mjs` | 專案的 `.github/workflows/auto-merge.yml` |

規則文字和外掛分開,是因為外掛不會載入 `CLAUDE.md`。

## 自動核准

```text
PR → 通知 → 核准規則 ─┬─ 低風險 → 併進最新的 main 並在 Linux 驗證 → Claude 獨立審查 ─┬─ 通過 → 自動合併
                      │                                                              └─ 其他 → 留言列出問題
                      └─ 高風險 → 留言請你看
```

- 流程與規則永遠使用 `main` 上的版本,PR 無法修改審它自己的規則。
- 進度在 repo 的 Actions 分頁看 `auto-merge`,不會顯示在 PR 頁面;結果會合併或留言。
- 高風險清單在 `.github/approval.json`,寫法說明在 `scripts/approve.mjs` 的 `matches`。
- 核准規則、`flow/`、`.claude/`、`CLAUDE.md`、`.gitattributes` 等會影響審查的檔案一律要人看,專案設定不能取消。
- 不想讓某個 PR 自動合併,就加上 `hold` 標籤;拿掉標籤會重新檢查。
- 合併後會對 `main` 再驗證一次。`main` 壞掉時,之後的 PR 驗證不會過,也就不會自動合併。
- 每次審查都會用到你的方案額度。

### 設定

1. 用 `claude setup-token` 產生權杖。
2. 在 GitHub 的 Settings → Environments 建立 `auto-merge`,Deployment branches 只允許 `main`,把權杖存成裡面的 secret `CLAUDE_CODE_OAUTH_TOKEN`。
3. 為 `main` 設定分支保護,要求經由 PR 修改,核准數設為 0。要求核准的話,自動合併會被 GitHub 拒絕。

第 2、3 步在公開 repo 或 GitHub Pro 以上才能設定。私有的免費 repo 只能把權杖存成一般的 repo secret,這時任何能推送分支的人(包括使用你帳號的 Claude)都可以在分支放自己的流程讀到它。沒有設定權杖時,不會自動合併。

## 把關規則

| 動作 | 結果 |
|---|---|
| 強制推送、直接推主分支、刪除遠端分支或 repo | 擋下 |
| Claude 自己合併或核准 PR、合併到主分支、發布版本、改憑證 | 詢問 |
| 捨棄整個資料夾的修改、`reset --hard`、`clean -f`、`branch -D`、`stash drop` | 詢問 |
| 不知道會推到哪個分支 | 詢問 |
| 檢查程式本身出錯 | 擋下 |

- 還原單一檔案不會詢問,那通常是 Claude 在還原自己剛才的修改。
- 涵蓋 Bash、PowerShell、桌面版終端機、context-mode 的執行工具,以及能合併 PR 或直接改檔案的 GitHub 工具。
- 需要 Node.js 與 Claude Code 2.1.295 以上。找不到 Node 時,所有 shell 指令都會被擋下;更舊的版本則會放行。
- 這是護欄,不是安全邊界。寫在腳本檔裡的指令看不到,也攔不住刻意繞過的寫法。

## 修改規則

1. 改 `rules/global.md`,並調高 `.claude-plugin/plugin.json` 的 `version`。
2. 執行 `node flow/scripts/build.mjs`,重新產生 `dist/cloud-setup.sh`。
3. 執行 `node --test "flow/tests/*.test.mjs"`。
4. 合併後,把 `dist/cloud-setup.sh` 更新到雲端環境的啟動腳本。

## 啟用外掛

- **雲端**:在 claude.ai 的外掛頁面加入這個 repo 並啟用 `flow`。只在本機安裝的外掛不會帶到雲端。
- **本機**:安裝到使用者範圍,所有專案都會生效。

## 本機試用,不影響全域設定

```
claude --plugin-dir ./flow
```
