// 執行:node --test "flow/tests/*.test.mjs"
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { test } from "node:test";
import { evaluate, matches, readReview, reviewComment, run } from "../scripts/approve.mjs";

const policy = JSON.parse(readFileSync(new URL("../../.github/approval.json", import.meta.url), "utf8"));
const sha = "abc";

function decide(paths, change = {}, rules = policy) {
  const files = paths.map((p) => (typeof p === "string" ? { filename: p } : p));
  const pr = {
    state: "open",
    draft: false,
    labels: [],
    changed_files: files.length,
    head: { sha },
    base: { ref: "main", repo: { default_branch: "main" } },
    ...change,
  };
  return evaluate({ policy: rules, pr, files, sha }).action;
}

test("一般修改交給 Claude 審查", () => {
  assert.equal(decide(["README.md"]), "review");
  assert.equal(decide(["frontend/src/views/OrderView.vue", "backend/internal/service/orders.go"]), "review");
});

test("核准規則與會影響 Claude 的檔案一定要人看,專案設定不能取消", () => {
  const paths = [
    ".github/approval.json",
    ".github/workflows/auto-merge.yml",
    ".GitHub/workflows/x.yml",
    "flow/hooks/guard.mjs",
    ".claude/settings.json",
    "CLAUDE.md",
    "backend/CLAUDE.md",
    "frontend/.mcp.json",
  ];
  for (const path of paths) assert.equal(decide([path], {}, { needsHuman: [] }), "human", path);
});

test("專案指定的高風險檔案要人看", () => {
  assert.equal(decide(["backend/internal/store/sqlite/migrations/003_tax_id.sql"]), "human");
  assert.equal(decide(["backend/internal/auth/password.go"]), "human");
  assert.equal(decide(["scripts/verify.mjs"]), "human");
});

test("混在很多檔案裡、或靠改名搬走,也會被發現", () => {
  assert.equal(decide(["README.md", "docs/a.md", "backend/internal/auth/token.go"]), "human");
  assert.equal(decide([{ filename: "backend/x.go", previous_filename: "backend/internal/auth/token.go" }]), "human");
});

test("名稱相近的檔案不會誤判", () => {
  assert.equal(matches("flow/", "workflow/a.md"), false);
  assert.equal(matches("CLAUDE.md", "docs/NOT-CLAUDE.md"), false);
  assert.equal(matches("scripts/verify.mjs", "x/scripts/verify.mjs"), false);
});

test("檔案清單不完整或規則檔有問題時,不自動核准", () => {
  assert.equal(decide(["README.md"], { changed_files: 2 }), "human");
  assert.equal(decide([], { changed_files: 0 }), "human");
  for (const broken of [null, {}, { needsHuman: "flow/" }, { needsHuman: [""] }, { needsHuman: [1] }]) {
    assert.equal(decide(["README.md"], {}, broken), "human");
  }
});

test("草稿、已關閉、有新提交、標記 hold、目標不是主分支都不處理", () => {
  const cases = [
    { draft: true },
    { state: "closed" },
    { head: { sha: "newer" } },
    { labels: [{ name: "hold" }] },
    { base: { ref: "dev", repo: { default_branch: "main" } } },
  ];
  for (const change of cases) assert.equal(decide(["README.md"], change), "skip", JSON.stringify(change));
});

test("只有明確的 PASS 才算通過", () => {
  assert.equal(readReview('{"verdict":"PASS","summary":"好","findings":[]}').verdict, "PASS");
  assert.equal(readReview('{"verdict":"FAIL"}').verdict, "FAIL");
  for (const bad of [undefined, "", "null", "PASS", "{}", '{"verdict":"pass"}', '{"verdict":true}']) {
    assert.equal(readReview(bad).verdict, "BLOCKED", String(bad));
  }
});

test("留言會列出問題位置", () => {
  const body = reviewComment({
    verdict: "FAIL",
    summary: "金額算錯",
    findings: [{ severity: "高", file: "a.go", line: 3, problem: "少乘數量" }],
  });
  assert.match(body, /沒有通過/);
  assert.match(body, /`a\.go:3`:少乘數量/);
});

// 假的 GitHub:記錄留言與合併,不會真的連線
function simulate(command, { paths = ["README.md"], review, headNow = sha } = {}) {
  const calls = [];
  const head = { number: 7, state: "open", draft: false, labels: [], head: { sha: headNow } };
  const pr = { ...head, changed_files: paths.length, base: { ref: "main", repo: { default_branch: "main" } } };
  const gh = (args, input) => {
    const path = args.at(-1);
    if (args[0] !== "api") calls.push([args.slice(0, 2).join(" "), args, input]);
    else if (path.endsWith("/pulls")) return JSON.stringify([{ ...head, head: { sha } }]);
    else if (path.includes("/files")) return JSON.stringify([paths.map((filename) => ({ filename }))]);
    else return JSON.stringify(pr);
  };
  run(command, { GITHUB_REPOSITORY: "me/x", HEAD_SHA: sha, REVIEW: review }, gh, policy);
  return calls;
}

test("模擬:審查通過才合併,而且鎖定審查過的提交", () => {
  const [[action, args]] = simulate("finish", { review: '{"verdict":"PASS"}' });
  assert.equal(action, "pr merge");
  assert.equal(args[args.indexOf("--match-head-commit") + 1], sha);
});

test("模擬:沒通過、沒結果、需要人看或有新提交時,都不會合併", () => {
  const actions = (options) => simulate("finish", options).map(([action]) => action);
  assert.deepEqual(actions({ review: '{"verdict":"FAIL","summary":"有錯"}' }), ["pr comment"]);
  assert.deepEqual(actions({ review: "" }), ["pr comment"]);
  assert.deepEqual(actions({ review: '{"verdict":"PASS"}', paths: ["flow/hooks/guard.mjs"] }), []);
  assert.deepEqual(actions({ review: '{"verdict":"PASS"}', headNow: "newer" }), []);
});

test("模擬:檢查階段只留言,不合併", () => {
  assert.deepEqual(simulate("check"), []);
  const [[action, , body]] = simulate("check", { paths: ["CLAUDE.md"] });
  assert.equal(action, "pr comment");
  assert.match(body, /需要你看過/);
});
