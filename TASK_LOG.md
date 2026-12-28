# TASK_LOG

## 雲端主控遷移,階段 0(2026-12-28)

計畫見 [flow/docs/plan.md](flow/docs/plan.md)。之後的紀錄寫在 PR 說明,這裡只記沒有 PR 的工作。

- **範圍**:使用者指定 snack-pos 為可任意操作的試驗場。產品程式沒有修改。
- **決策**:新做法和舊規則衝突時放棄舊規則;合併交給 GitHub Actions,Claude 自己不合併。
- **已驗證**:GitHub 的 Linux 環境上,流程測試、瀏覽器畫面與實際點餐都通過。
- **未驗證**:把關 Hook 還沒在真正的 Claude Code session 觸發過;自動核准要等合併進 `main` 並設定權杖後才能實測。
