// 進入點:從標準輸入讀取 Claude 要執行的工具呼叫,輸出擋下或詢問的決定。規則都在 inspect.mjs。
// 這個檔案一執行就檢查,不判斷自己是不是被直接執行;經由連結啟動時那種判斷會失準,變成默默放行。
import { readFileSync } from "node:fs";

function respond(decision, reason) {
  const hookSpecificOutput = {
    hookEventName: "PreToolUse",
    permissionDecision: decision,
    permissionDecisionReason: `[flow 把關] ${reason}`,
  };
  process.stdout.write(JSON.stringify({ hookSpecificOutput }));
}

try {
  const { decide, withPurpose } = await import("./inspect.mjs");
  const call = JSON.parse(readFileSync(0, "utf8"));
  const verdict = withPurpose(decide(call), call);
  if (verdict) respond(verdict.decision, verdict.reason);
} catch (error) {
  // 檢查不了就當作不安全,不可放行
  respond("deny", `檢查失敗,先擋下:${error.message}`);
}
