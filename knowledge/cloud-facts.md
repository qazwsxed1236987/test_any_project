# 雲端遷移事實摘要

查證日期:2026-12-28。官方文件網址省略共同前綴 `https://code.claude.com/docs/en/`。

## 設定會不會進雲端

| 項目 | 雲端單一 repo session | Projects 雲端執行緒 | 來源 |
|---|---|---|---|
| repo 根目錄 `CLAUDE.md` | 載入 | 載入 | cloud-environments.md、claude-projects.md |
| repo `.claude/skills/` | 載入 | 載入(少數情況除外) | 同上 |
| repo `.claude/settings.json` 的 Hook、deny、ask | 執行(限單一 repo 起始的 session) | 不執行 | 同上、settings.md |
| `~/.claude/CLAUDE.md`、`~/.claude/skills/` | 不載入 | 不載入 | cloud-environments.md |
| 在 claude.ai 帳號啟用的 Skills | 載入 | 載入 | skills.md |

- 個人偏好可用環境的 setup script 寫入 `~/.claude/CLAUDE.md`(cloud-environments.md)。
- 同名 Skill:個人版優先於專案版,也會蓋過內建版(skills.md)。

## 全域生效的方式

- 在 claude.ai 帳號啟用的外掛,會下載到雲端 session、Projects 執行緒與登入同帳號的終端機 session(plugins/loading.md、claude-projects.md)。
- 外掛可包含 Skills、agents、Hook、MCP;不會載入外掛根目錄的 CLAUDE.md(plugins/components.md)。
- 外掛可以用 `SessionStart` 與 `SubagentStart` Hook 帶入文字,每段上限 10,000 字,超過時 Claude 只會看到 2,000 字的預覽(hooks.md)。實測(2027-01-01,Claude Code 2.1.358):主對話與 `general-purpose` 子代理都收得到。
- `SessionStart` 的來源有 `startup`、`resume`、`clear`、`compact`、`fork`(hooks.md)。官方沒有寫明雲端的新對話是哪一種。實測:接續時再帶入相同的文字,Claude Code 只會留一份。Explore、Plan 子代理不讀 `CLAUDE.md`(sub-agents.md)。
- 外掛 Hook 在 Claude Code 會載入。實測(2026-12-28):帳號外掛的 Hook 在雲端 session 有效。
- 個人帳號可上傳 zip,或加入 GitHub repo 當來源;私有 repo 需授權 Claude GitHub App(claude.com/docs/plugins/overview)。
- 外掛 Skill 帶前綴,不會與 ~/.claude/skills 的同名 Skill 衝突(skills.md)。
- Hook 可設 onFailure 為 block,失敗時擋下動作;決定優先順序為 deny > defer > ask > allow(hooks.md)。
- 環境啟動腳本檔案上限 64 KB。執行結果會存成快照,新 session 直接沿用;腳本或允許的網域變更,或約兩天過期後才重新執行(cloud-environments.md)。
- 啟動腳本結束碼不是 0 時,session 可能無法啟動(cloud-environments.md)。
- 自己開的雲端對話用畫面上選的環境;官方沒有寫網頁、手機與 App 怎麼設定個人的預設環境(cloud-environments.md)。實測:App 列出的預設在 2026-12-28 是 `flow`,2027-01-01 變成 `Default`,原因不明。
- 自己加入的 GitHub 外掛來源要按「檢查更新」或開啟「自動同步」才會更新(claude.com/docs/plugins/overview)。文件沒寫同步間隔,實測見「外掛同步與權限詢問」。

## 權限與安全

- 雲端支援 Accept edits、Plan、Auto,不支援 Bypass(desktop.md)。
- 雲端排程從 Auto 模式開始,不能選權限模式(routines.md)。
- GitHub 代理擋分支刪除與非分支推送,但不限制推到哪個分支(cloud-environments.md)。
- `Bash(git push *)` 擋不到 `git -C . push` 這類寫法(permissions.md)。
- Auto 模式不保證安全;Bash 沙箱支援 macOS、Linux、WSL2,不支援 Windows 原生(permission-modes.md、sandboxing.md)。
- 雲端連接本機:可碰到指定資料夾以外的檔案,Auto 模式不先詢問,Windows 無沙箱;需 x64 Windows 版 Claude Desktop v19.28495.0 以上,逐步開放中(claude-code-on-the-web.md)。

## 環境

- 預裝 Node.js、Python、Go、git、gh、jq、Docker、PostgreSQL、Chrome;約 4 vCPU、16 GB RAM、30 GB 磁碟(cloud-environments.md)。
- VM 回收後,未推送的 commit 與檔案修改不會還原(claude-code-on-the-web.md)。
- 網路分 None、Limited、Full;Limited 含常用套件來源與 GitHub,包括 `raw.githubusercontent.com`(cloud-environments.md)。
- 雲端與本機共用同一份方案用量;Projects 用量較快,Pro 方案尤其明顯(claude-code-on-the-web.md、claude-projects.md)。
- 手機推播:文件明確寫的是 Remote Control;雲端 session 是否推播 UNKNOWN(mobile.md)。

## 方案限制

- 代管的 Code Review、PR Steward、Claude Approvals 只限 Team 與 Enterprise(claude-ship.md)。
- 分支保護與 rulesets:公開 repo 可用 GitHub Free;私有 repo 需 GitHub Pro 以上(docs.github.com,About protected branches、About rulesets)。

## GitHub Actions 上的 Claude

- 訂閱方案(含 Pro)可用 `claude setup-token` 產生權杖,存成 repo secret `CLAUDE_CODE_OAUTH_TOKEN`(github-actions.md)。
- `workflow_run` 觸發的流程使用預設分支上的版本,PR 無法修改它。
- 公開 repo 預設禁止 `pull_request_target`,流程會直接顯示啟動失敗(docs.github.com,Securely using pull_request_target)。
- Auto 模式預設不讓 Claude 合併沒有人核准的 PR,或核准自己的 PR(permission-modes.md),所以合併交給 GitHub Actions 執行。

## 實測

- 依賴 `jq` 的現成 Git 防護腳本,在沒有 `jq` 的電腦上會直接放行;flow 的把關改用 Node。
- 從桌面版 session 啟動的 `claude` 指令不能沿用桌面版的登入,需要另外登入。

## Projects 的建立與執行緒(2026-12-30 查證)

失效條件:Projects 結束公開測試,或官方文件更新。

- 確認 Pro 方案有沒有 Projects:打開 claude.ai/code/projects/browse,看到 New project 或 New 按鈕就是有;顯示 Page not found 代表可能還沒開放(claude-projects.md)。
- 執行緒使用專案設定裡選的雲端環境,沒選之前用預設環境(claude-projects.md、cloud-environments.md)。全域規則改由 `flow` 外掛帶入後,不用再選有啟動腳本的環境;外掛的 Hook 在執行緒有沒有作用還沒測過。
- 專案的指示、repo、環境改了之後,只對新的執行緒有效,已在執行的不受影響(claude-projects.md)。
- 建立第一個專案後,如果沒有先傳訊息,Claude 會自己先跑一輪,會用到額度(claude-projects.md)。

## Projects 實測(2026-12-30)

- 這次從專案外的雲端對話傳不了訊息給專案對話,由使用者貼上(使用者回報,執行緒沒有重現)。
- 專案執行緒(工作 2)實際看到:`~/.claude/CLAUDE.md` 存在,標題是「全域工作流程(雲端優先)」,內容有載入對話;技能清單有 flow:coordinator、flow:planner、flow:reviewer、flow:verifier;外掛檔案(含 `hooks/hooks.json`)在 `~/.claude/plugins/synced/` 底下。外掛的 Hook 有沒有實際觸發:沒有測試。

## 雲端排程(2026-12-31 查證)

- 管理頁面是 claude.ai/code/routines。點進排程後,上方的開關可以暫停,名稱旁的選單可以刪除,History 列出每次執行(routines.md)。
- 每次執行都重新下載 repo 的預設分支,成果推到 `claude/` 開頭的分支。剛好在整點的排程可能晚幾分鐘開始(routines.md)。
- 在網頁建立時,預設會帶上所有已連接的服務(routines.md)。
- 實測:從雲端對話用內建工具建立的排程不會帶上 repo,要到管理頁面另外加。測試用的那個已經刪除。

## GitHub Actions 的快取與主機(2026-12-31 查證)

失效條件:GitHub 調整預設值,或 actionlint 支援 `cache-mode`。兩篇公告在雲端環境連不到,只看到搜尋摘要。

- `workflow_run` 觸發的流程,對主分支的快取預設只能讀;`push` 與 `workflow_dispatch` 可以寫(GitHub Changelog 2026-06-26)。實測:自動合併由 PR 觸發時,紀錄寫 `Cache mode: read`(run 52783575796);由 `finish` 重新啟動時是 `write`(run 52784216457)。
- `cache-mode: read` 可以把一個工作鎖成唯讀(GitHub Changelog 2026-09-10)。目前最新的 actionlint 1.7.12 還不認得它,會當成錯誤(實測)。
- 主機速度差很多,最明顯的是第一次打開 Chrome。有紀錄的 37 次裡,25 次在 10 秒內,10 次是 10 到 20 秒,另外兩次是 36 與 44 秒(run 52984044549、52991868607)。

## 外掛同步與權限詢問(2027-01-01 實測)

失效條件:桌面 App 或外掛的同步方式改變。

- 外掛合併進 `main` 後,同步到桌面 App 三次分別花了 14、16 與 19 分鐘,App 不用重開。雲端量過一次(2027-01-01):合併 2 分 11 秒後開的新對話已經是新版。
- 同步會直接更新原本的資料夾。已經開著的本機對話不用重開,Hook 的判斷就換成新版;比對規則(`hooks.json` 的 `matcher`)會不會一起換沒有測。
- 雲端對話遇到 Hook 決定為 ask 時,會停下來等使用者,有一次等了 38 分鐘。從外面看像是卡住,紀錄停在還沒有結果的指令上。
- 等待詢問時傳新訊息給那個對話,詢問會自動關閉,那個動作不會執行。
- 雲端的系統暫存資料夾是 `/tmp`,Claude 放測試副本的資料夾就在裡面。
- 從桌面 App 開的雲端對話,只有第一回合結束時會通知開它的對話,之後的進度要自己去讀(2027-01-01 實測)。雲端對話再開的雲端子對話,可以主動把結果傳回來(同日實測)。電腦上的對話傳得到訊息給雲端對話;沒有開啟遙控(Remote Control)時,雲端傳不回電腦(傳訊工具的說明)。
