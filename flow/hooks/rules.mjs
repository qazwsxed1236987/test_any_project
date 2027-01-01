// 對話或子代理開始時,帶入 rules/global.md 的全域規則。
// 規則跟著外掛走,所以不用選雲端環境,改了規則也不必等環境的快取過期。
import { readFileSync } from "node:fs";
import { homedir } from "node:os";
import { join } from "node:path";

// 只有換行格式,或啟動腳本加的版本註解不同時,仍算同一份規則
const clean = (text) => text.replaceAll("\r\n", "\n").replace(/^<!-- flow .* 內嵌版本 -->\n/, "").trim();

// Claude 自己會讀的個人規則。沒有或讀不到就當作空的,照常帶入
function personal() {
  try {
    return readFileSync(join(process.env.CLAUDE_CONFIG_DIR || join(homedir(), ".claude"), "CLAUDE.md"), "utf8");
  } catch {
    return "";
  }
}

let hookEventName = "SessionStart";
let additionalContext = "";
try {
  hookEventName = JSON.parse(readFileSync(0, "utf8")).hook_event_name;
  const rules = clean(readFileSync(new URL("../rules/global.md", import.meta.url), "utf8"));
  if (!rules) throw new Error("規則檔是空的");
  // 要完全相同才算已經有同一份。只看有沒有包含的話,新版刪掉的規則會繼續生效
  if (clean(personal()) !== rules) {
    additionalContext = `以下是使用者的全域規則,由 flow 外掛帶入,效力和 ~/.claude/CLAUDE.md 相同。兩邊內容不同時,以這裡為準。\n\n${rules}`;
  }
} catch (error) {
  // 不可以默默少了規則
  additionalContext = `flow 外掛讀不到全域規則(${error.message})。動工前先告訴使用者。`;
}
if (additionalContext) process.stdout.write(JSON.stringify({ hookSpecificOutput: { hookEventName, additionalContext } }));
