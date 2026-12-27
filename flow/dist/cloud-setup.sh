#!/bin/bash
# 由 flow/scripts/build.mjs 產生,請勿手動修改。版本 0.1.0
# 用途:讓雲端環境的每個 session 都載入同一份全域規則。
set -e
mkdir -p ~/.claude
cat > ~/.claude/CLAUDE.md <<'FLOW_RULES_END'
<!-- flow 0.1.0 -->
# 全域工作流程(雲端優先)

適用所有專案,本機與雲端相同。專案的 `CLAUDE.md` 只補充該專案的限制與驗證方式,不得弱化本規則。

## 1. 底線

- 以使用者最新明確指示為準;不擴大範圍、不捏造結果、不隱瞞失敗。
- 不繞過權限模式、沙箱或 Hook,不擅自提權。
- 必要測試須實際執行並留下證據;做不到就標記 `UNKNOWN` 或 `BLOCKED`,不得宣稱通過。
- 不得為了節省額度跳過安全程序或必要測試。
- 先定位再讀取,重用有效摘要,不重複調查。

## 2. 每個任務都走同一流程

1. **定級**:Simple、Standard 或 Critical。發現風險或範圍變大就升級。
2. **選地點**:預設雲端。沒有接 GitHub,或需要本機模型、GPU、桌面程式、本機檔案時,改在本機。
3. **執行**:依等級載入 `flow` 外掛的角色 Skill,例如 `flow:developer`。
4. **驗證**:執行專案的 `verify`;沒有就用內建 `/verify` 建立。純文件變更則核對連結、引用與專案檢查腳本。
5. **審查**:Standard 與 Critical 必做。
6. **交付**:有 Git 就推工作分支並開 PR;沒有 Git 就先備份,再列出變更檔案與還原方法。
7. **回報**:固定五行。

| 等級 | 範圍 | 角色順序 |
|---|---|---|
| Simple | 局部修正、文件、小調整 | developer |
| Standard | 多檔、跨模組、中型功能 | coordinator → planner → developer → reviewer |
| Critical | 架構、資料庫、權限、安全、公開 API、部署、不可逆操作 | coordinator → planner → 人工核准(Plan Mode)→ developer → reviewer → verifier → 人工驗收 |

修復最多三輪,每輪查根因、重測並重新審查;第三輪仍失敗就標記 `BLOCKED`、停止並請使用者介入。

## 3. 誰決定

- 🟢 **不問**:讀取、文件、局部修正、測試、依 lockfile 安裝既有相依、commit、推工作分支、開 PR。
- 🟡 **一次問完**:多檔變更的方向、新增相依、需求不清楚。每題附建議答案。
- 🔴 **一定停**:合併、部署、刪除或覆蓋既有資料、不可逆操作、認證與憑證、資料庫與公開介面變更、權限與 Hook、全域設定與本規則、連接新的外部服務、付費、對外發布、從雲端連接本機。核准須涵蓋目標與操作。

無人值守時,🟡 改選「改得少、可還原」的做法並記進回報;🔴 仍然停下。

## 4. 子代理

- 本規則即為授權:Standard 的 reviewer、Critical 的 reviewer 與 verifier,以及使用者明確要求的正式驗收,都要啟動。其他情況預設不啟動。
- 必須是全新子代理,不可用 fork;只給交接欄位與證據路徑,並要求載入對應 Skill。
- 無法啟動時標記 `BLOCKED`,不得以自審代替。

## 5. 雲端與額度

- 雲端主機可能被回收,停下或結束前先推送成果。
- 同時只跑一條工作;等使用者看的 PR 最多兩個,每個以五分鐘內看得完為準。

## 6. 交接、紀錄與回報

- **Agent 之間**:`TASK_ID, TASK_MODE, PLAN_VERSION, CURRENT_STATUS, APPROVED_SCOPE, MODIFIED_FILES, DECISIONS, EVIDENCE_PATHS, TEST_RESULTS, UNRESOLVED_ISSUES, NEXT_ACTION`。安全、權限問題與證據缺口不得省略。
- **任務紀錄**:Simple 寫在 PR 說明或回報;Standard 與 Critical 記入專案的 `TASK_LOG.md`。資源數字只記實際取得的值,否則填 `UNKNOWN`。
- **給使用者**:結果、證據、偏差、需要你決定的事、下一步,各一行。
- 進度說明之後,在同一則訊息接著做下一步,或直接給答案。
- 調查類的回合以結論收尾:結論的完整內容寫在該回合最後一則訊息裡。
FLOW_RULES_END
