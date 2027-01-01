# flow:全域工作流程

讓所有專案不論在本機或雲端都走同一套流程。流程在 snack-pos 測試並定案,之後可整個資料夾搬到獨立的 repo。

![運作方式:使用者核准一次任務單,總管拆成小工單建造並開 PR,改到名單內的檔案才請使用者按合併,其他由 GitHub 自動合併。](docs/how-it-works.svg)

你只有兩個動作:核准任務單,以及碰到高風險時點頭,最常見的是按合併。收到任務單後回覆「核准」就會開始,要決定的事都照建議。誰負責什麼、怎麼使用和驗收結果,見 [docs/plan.md](docs/plan.md)。

| 內容 | 位置 | 怎麼生效 |
|---|---|---|
| 全域規則 | `rules/global.md` | 啟用 `flow` 外掛。對話與子代理開始時,由 `hooks/rules.mjs` 帶入 |
| 總管、任務單、審查、驗收的 Skill | `skills/` | 同上 |
| 危險指令把關 | `hooks/` | 同上 |
| 自動核准 | `scripts/approve.mjs` | 專案的 `.github/workflows/auto-merge.yml` |

外掛不會載入 `CLAUDE.md`,所以規則用 Hook 帶入。外掛跟著帳號走,不用選雲端環境。`~/.claude/CLAUDE.md` 和外掛的規則完全相同時不重複帶入;只要不同,就帶入並以外掛的為準。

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
- 一個 PR 刪除 10 個以上的檔案也一律要人看,專案設定不能取消。改名不算刪除。
- 不想讓某個 PR 自動合併,就加上 `hold` 標籤;拿掉標籤會重新檢查。
- 合併後會對 `main` 再驗證一次。`main` 壞掉時,之後的 PR 驗證不會過,也就不會自動合併。
- 每次審查都會用到你的方案額度。

### 設定

這是 snack-pos 的設定。其他專案還要先放進 GitHub 流程和核准程式,做法等處理[缺口 3](docs/plan.md#2-驗收結果) 時再定。

1. 用 `claude setup-token` 產生權杖。
2. 在 GitHub 的 Settings → Environments 建立 `auto-merge`,Deployment branches 只允許 `main`,把權杖存成裡面的 secret `CLAUDE_CODE_OAUTH_TOKEN`。
3. 為 `main` 設定分支保護,要求經由 PR 修改,核准數設為 0。要求核准的話,自動合併會被 GitHub 拒絕。

第 2、3 步在公開 repo 或 GitHub Pro 以上才能設定。私有的免費 repo 只能把權杖存成一般的 repo secret,這時任何能推送分支的人(包括使用你帳號的 Claude)都可以在分支放自己的流程讀到它。沒有設定權杖時,不會自動合併。

## 把關規則

| 動作 | 結果 |
|---|---|
| 強制推送、直接推主分支、刪除遠端分支或 repo | 擋下 |
| Claude 自己合併或核准 PR、合併到主分支、發布版本、改憑證、觸發 `verify` 以外的 GitHub 流程 | 詢問 |
| 捨棄整個資料夾的修改、`reset --hard`、`clean -f`、`branch -D`、`stash drop` | 詢問 |
| 不知道會推到哪個分支 | 詢問 |
| 檢查程式本身出錯 | 擋下 |

- 詢問時一定附上一句中文用意。Claude 沒寫的話會先被擋下來重寫,不會拿看不懂的指令問你。終端機與 context-mode 的工具沒有地方寫用意,會請 Claude 改用 Bash 或 PowerShell。
- 還原單一檔案不會詢問,那通常是 Claude 在還原自己剛才的修改。
- 只是測試的動作不會詢問:用 `gh` 觸發名稱是 `verify` 的 GitHub 流程,以及捨棄系統暫存資料夾裡獨立副本的修改。所以會部署或改資料的流程不要取名 `verify`。
- 這兩種動作要把 `verify.yml` 或副本的完整路徑(`git -C 完整路徑`)直接寫在指令裡才放行。用變數或 `cd` 時無法確定,會擋下來請 Claude 寫清楚,不會拿來問你。
- 涵蓋 Bash、PowerShell、桌面版終端機、context-mode 的執行工具,以及能合併 PR 或直接改檔案的 GitHub 工具。
- 需要 Node.js 與 Claude Code 2.1.295 以上。找不到 Node 時,規則不會帶入,所有 shell 指令也都會被擋下;更舊的版本則會放行。
- 這是護欄,不是安全邊界。寫在腳本檔裡的指令看不到,也攔不住刻意繞過的寫法。

## 修改規則

1. 改 `rules/global.md` 或 `skills/`,並調高 `.claude-plugin/plugin.json` 的 `version`。
2. 執行 `node flow/scripts/build.mjs`,重新產生 `dist/cloud-setup.sh`。
3. 執行 `node --test "flow/tests/*.test.mjs"`。
4. 合併進 `main`,外掛同步後就生效。不必重新上傳啟動腳本,也不必換本機的 `~/.claude/CLAUDE.md`。

規則最多 9,800 字,超過時 Claude 只會看到開頭,`build.mjs` 會擋下。

### 多久會更新到雲端

新開的對話會用新版。接續的舊對話也會加上新版規則,舊版留到壓縮為止。`rules/`、`skills/`、`hooks/` 都跟著外掛同步:外掛來源開啟自動同步就會自己更新,實測同步到雲端約 2 分鐘,同步到桌面 App 要 14 到 19 分鐘;沒開啟就要按檢查更新。

- **確認有沒有讀到**:在新的雲端對話問「你的全域規則標題是什麼?」,應該回答「全域工作流程(雲端優先)」。
- **`flow` 環境的啟動腳本是備用**:它另外把規則寫進 `~/.claude/CLAUDE.md`,最慢約兩天才換新。改了腳本本身,要重新上傳 `dist/cloud-setup.sh`。

## 啟用外掛

- **雲端**:在 claude.ai 的外掛頁面加入這個 repo、啟用 `flow`,並開啟這個來源的自動同步。只在本機安裝的外掛不會帶到雲端。
- **本機**:已由 claude.ai 帳號同步到桌面 App,不用另外安裝。

## 本機試用,不影響全域設定

```
claude --plugin-dir ./flow
```
