// 執行:node --test "flow/tests/*.test.mjs"
// 實際執行 hooks/rules.mjs。個人規則放在暫存資料夾,不會讀到真正的 ~/.claude。
import assert from "node:assert/strict";
import { execFileSync } from "node:child_process";
import { cpSync, mkdirSync, mkdtempSync, readFileSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { test } from "node:test";
import { fileURLToPath } from "node:url";

const flow = fileURLToPath(new URL("..", import.meta.url));
const rules = readFileSync(join(flow, "rules/global.md"), "utf8").replaceAll("\r\n", "\n").trim();
const { hooks } = JSON.parse(readFileSync(join(flow, "hooks/hooks.json"), "utf8"));
const CONTEXT_LIMIT = 10_000; // 超過時 Claude 只會看到前 2,000 字的預覽

// personal 是 ~/.claude/CLAUDE.md 的內容,null 表示沒有這個檔案。rulesFile 可換掉外掛裡的規則檔。
function run({ personal = null, event = "SessionStart", rulesFile, input = JSON.stringify({ hook_event_name: event }) } = {}) {
  const temp = mkdtempSync(join(tmpdir(), "flow-rules-"));
  try {
    let plugin = flow;
    if (rulesFile !== undefined) {
      plugin = join(temp, "plugin");
      cpSync(join(flow, "hooks"), join(plugin, "hooks"), { recursive: true });
      mkdirSync(join(plugin, "rules"));
      if (rulesFile !== null) writeFileSync(join(plugin, "rules/global.md"), rulesFile);
    }
    if (personal !== null) writeFileSync(join(temp, "CLAUDE.md"), personal);
    const out = execFileSync(process.execPath, [join(plugin, "hooks/rules.mjs")], {
      input,
      encoding: "utf8",
      env: { ...process.env, CLAUDE_CONFIG_DIR: temp },
    });
    return out && JSON.parse(out).hookSpecificOutput;
  } finally {
    rmSync(temp, { recursive: true, force: true });
  }
}

for (const event of ["SessionStart", "SubagentStart"]) {
  test(`${event}:沒有個人規則時帶入整份規則`, () => {
    const { hookEventName, additionalContext } = run({ event });
    assert.equal(hookEventName, event);
    assert.ok(additionalContext.endsWith(rules));
    assert.ok(additionalContext.length < CONTEXT_LIMIT);
  });
}

for (const [name, personal] of [
  ["同一份", rules],
  ["Windows 換行", rules.replaceAll("\n", "\r\n")],
  ["啟動腳本內嵌的版本", `<!-- flow 0.5.0 內嵌版本 -->\n${rules}\n`],
]) {
  test(`個人規則是${name}時不重複帶入`, () => assert.equal(run({ personal }), ""));
}

for (const [name, personal] of [
  ["舊版", rules.replace("大量刪除", "刪除")],
  ["舊版,新版刪掉了最後一條", `${rules}\n- 已經刪掉的規則\n`],
  ["舊版,新版刪掉了開頭", `# 舊標題\n\n${rules}`],
  ["同一份,但整份包在註解裡", `<!--\n${rules}\n-->`],
  ["只有一半", rules.slice(0, rules.length / 2)],
  ["別的內容", "# 其他規則\n"],
  ["空的", ""],
]) {
  test(`個人規則是${name}時帶入,並說明以外掛的為準`, () => {
    const { additionalContext } = run({ personal });
    assert.ok(additionalContext.endsWith(rules));
    assert.match(additionalContext, /不同時,以這裡為準/);
  });
}

for (const [name, options] of [
  ["規則檔不見", { rulesFile: null }],
  ["規則檔是空的", { rulesFile: "\n" }],
  ["輸入不是 JSON", { input: "壞掉" }],
]) {
  test(`${name}時請 Claude 先告訴使用者,不可以默默略過`, () => {
    const { hookEventName, additionalContext } = run({ personal: rules, ...options });
    assert.equal(hookEventName, "SessionStart");
    assert.match(additionalContext, /讀不到全域規則.*先告訴使用者/);
  });
}

// 開始、接續、分支、清除、壓縮都要帶入:官方沒有寫明雲端的新對話算哪一種,而接續時 Claude Code 對相同的文字只會留一份。
// 官方的 Explore、Plan 等子代理本來就不讀個人規則。
test("Hook 的比對條件", () => {
  assert.ok(hooks.SessionStart.some(({ matcher }) => matcher === undefined));
  const matches = (type) => hooks.SubagentStart.some(({ matcher }) => new RegExp(matcher).test(type));
  for (const type of ["general-purpose", "claude", "my-agent", "Planner"]) assert.ok(matches(type), type);
  for (const type of ["Explore", "Plan", "web-fetch", "fork"]) assert.ok(!matches(type), type);
});
