// 執行:node --test "flow/tests/*.test.mjs"
import assert from "node:assert/strict";
import { execFileSync } from "node:child_process";
import { readFileSync } from "node:fs";
import { test } from "node:test";
import { fileURLToPath } from "node:url";
import { evaluate, matches, readReview, reviewComment, run } from "../scripts/approve.mjs";

const root = fileURLToPath(new URL("../..", import.meta.url));
const policy = JSON.parse(readFileSync(`${root}/.github/approval.json`, "utf8"));
const sha = "abc";

function pullRequest(paths, change = {}) {
  const files = paths.map((p) => (typeof p === "string" ? { filename: p } : p));
  const pr = {
    state: "open",
    draft: false,
    labels: [],
    changed_files: files.length,
    head: { sha, repo: { full_name: "me/x" } },
    base: { ref: "main", repo: { default_branch: "main", full_name: "me/x" } },
    ...change,
  };
  return { pr, files };
}
const decide = (paths, change, rules = policy) => evaluate({ policy: rules, ...pullRequest(paths, change) }).action;

test("一般修改交給 Claude 審查", () => {
  assert.equal(decide(["README.md"]), "review");
  assert.equal(decide(["frontend/src/views/OrderView.vue", "backend/internal/service/orders.go"]), "review");
});

test("會影響核准規則、Claude 或審查方式的檔案一定要人看,專案設定不能取消", () => {
  const paths = [
    ".github/approval.json",
    ".GitHub/workflows/x.yml",
    "flow/hooks/guard.mjs",
    ".claude/settings.json",
    "backend/.claude/rules/x.md",
    "CLAUDE.md",
    "backend/CLAUDE.md",
    "backend/CLAUDE.local.md",
    "frontend/.mcp.json",
    "backend/.gitattributes",
    ".gitmodules",
    ".npmrc",
  ];
  for (const path of paths) assert.equal(decide([path], {}, { needsHuman: [] }), "human", path);
});

test("登入、加密、備份、資料庫結構、相依與驗證方式要人看", () => {
  const paths = [
    "backend/internal/store/sqlite/migrations/003_tax_id.sql",
    "backend/internal/auth/password.go",
    "backend/internal/service/auth.go",
    "backend/internal/httpapi/auth.go",
    "backend/internal/httpapi/router.go",
    "backend/internal/store/sqlite/users.go",
    "backend/internal/domain/user.go",
    "backend/internal/config/config.go",
    "backend/cmd/server/commands.go",
    "backend/internal/httpapi/backups.go",
    "restore.ps1",
    "scripts/verify.mjs",
    "frontend/package.json",
    "frontend/vite.config.js",
  ];
  for (const path of paths) assert.equal(decide([path]), "human", path);
});

test("核准規則指到的路徑都存在,改名後不會默默失效", () => {
  const tracked = execFileSync("git", ["ls-files"], { cwd: root, encoding: "utf8" }).split("\n");
  for (const rule of policy.needsHuman) assert.ok(tracked.some((path) => matches(rule, path)), rule);
});

test("程式裡處理密碼、權杖或角色的檔案都在清單內", () => {
  const pattern =
    "Hasher|HashToken|NewToken|NewTemporaryPassword|NewSetupCode|NewLimiter|LoadKey|LoadOrCreateKey|InsecureHTTP|http\\.Cookie|adminRole";
  const found = execFileSync("git", ["grep", "-lE", pattern, "--", "backend/*.go", ":!*_test.go"], { cwd: root, encoding: "utf8" });
  for (const path of found.trim().split("\n")) assert.equal(decide([path]), "human", path);
});

test("其他 repo 送來的 PR 要人看", () => {
  assert.equal(decide(["README.md"], { head: { sha, repo: { full_name: "someone/x" } } }), "human");
  assert.equal(decide(["README.md"], { head: { sha, repo: null } }), "human");
});

test("混在很多檔案裡、或靠改名搬走,也會被發現", () => {
  assert.equal(decide(["README.md", "docs/a.md", "backend/internal/auth/token.go"]), "human");
  assert.equal(decide([{ filename: "backend/x.go", previous_filename: "backend/internal/auth/token.go" }]), "human");
});

test("名稱相近的檔案不會誤判", () => {
  assert.equal(matches("flow/", "workflow/a.md"), false);
  assert.equal(matches("**/.claude/", "docs/x.claude/a.md"), false);
  assert.equal(matches("CLAUDE.md", "docs/NOT-CLAUDE.md"), false);
  assert.equal(matches("scripts/verify.mjs", "x/scripts/verify.mjs"), false);
});

// 很多個狀態相同的檔案,欄位和 GitHub 的檔案清單一樣
const manyFiles = (count, status) =>
  Array.from({ length: count }, (_, i) => ({
    filename: `docs/${i}.md`,
    previous_filename: status === "renamed" ? `old/${i}.md` : undefined,
    status,
  }));

test("刪除 10 個以上的檔案一定要人看,專案設定不能取消", () => {
  assert.equal(decide(manyFiles(9, "removed")), "review");
  assert.equal(decide(manyFiles(10, "removed")), "human");
  assert.equal(decide(manyFiles(10, "removed"), {}, { needsHuman: [] }), "human");
  for (const status of ["renamed", "modified", "added"]) assert.equal(decide(manyFiles(10, status)), "review", `${status} 不算刪除`);
  assert.equal(decide([...manyFiles(9, "removed"), { filename: "a.md", status: "renamed", previous_filename: "b.md" }]), "review");
});

test("刪除太多檔案時寫明刪了幾個,其他理由也照樣列出", () => {
  const { reasons } = evaluate({ policy, ...pullRequest([...manyFiles(12, "removed"), "CLAUDE.md"]) });
  assert.equal(reasons.length, 2);
  assert.match(reasons[0], /刪除 12 個檔案/);
  assert.match(reasons[1], /CLAUDE\.md/);
});

test("檔案清單不完整或規則檔有問題時,不自動核准", () => {
  assert.equal(decide(["README.md"], { changed_files: 2 }), "human");
  assert.equal(decide([], { changed_files: 0 }), "human");
  for (const broken of [null, {}, { needsHuman: "flow/" }, { needsHuman: [""] }, { needsHuman: [1] }]) {
    assert.equal(decide(["README.md"], {}, broken), "human");
  }
});

test("草稿、已關閉、標記 hold、目標不是主分支都不處理", () => {
  const cases = [
    { draft: true },
    { state: "closed" },
    { labels: [{ name: "hold" }] },
    { labels: [{ name: "Hold" }] },
    { base: { ref: "dev", repo: { default_branch: "main", full_name: "me/x" } } },
  ];
  for (const change of cases) assert.equal(decide(["README.md"], change), "skip", JSON.stringify(change));
});

test("只有明確而且不自相矛盾的 PASS 才算通過", () => {
  assert.equal(readReview('{"verdict":"PASS","summary":"好","findings":[]}').verdict, "PASS");
  assert.equal(readReview('{"verdict":"PASS","findings":[{"severity":"低"}]}').verdict, "PASS");
  assert.equal(readReview('{"verdict":"PASS","findings":[{"severity":"高"}]}').verdict, "FAIL");
  assert.equal(readReview('{"verdict":"FAIL"}').verdict, "FAIL");
  for (const bad of [undefined, "", "null", "PASS", "{}", '{"verdict":"pass"}', '{"verdict":true}']) {
    assert.equal(readReview(bad).verdict, "BLOCKED", String(bad));
  }
});

test("留言會列出問題位置", () => {
  const findings = [{ severity: "高", file: "a.go", line: 3, problem: "少乘數量" }];
  const body = reviewComment({ verdict: "FAIL", summary: "金額算錯", findings });
  assert.match(body, /沒有通過/);
  assert.match(body, /`a\.go:3`:少乘數量/);
});

// 假的 GitHub:記錄會做的動作,不會真的連線
const verified = "main-when-verified";
function simulate(command, { paths = ["README.md"], review, change, mainNow = verified, base = verified } = {}) {
  const { pr, files } = pullRequest(paths, change);
  const calls = [];
  const gh = (args, input) => {
    if (args[0] !== "api") calls.push({ action: args.slice(0, 2).join(" "), args, input });
    else if (args.at(-1).includes("/git/ref/heads/main")) return JSON.stringify({ object: { sha: mainNow } });
    else return JSON.stringify(args.at(-1).includes("/files") ? [files] : pr);
  };
  run(command, { GITHUB_REPOSITORY: "me/x", PR_NUMBER: "7", HEAD_SHA: sha, BASE_SHA: base, REVIEW: review }, gh, policy);
  return calls;
}
const actions = (options) => simulate("finish", options).map((call) => call.action);

test("模擬:通過才合併,鎖定審查過的提交,並對主分支再驗證一次", () => {
  const [merge, verify, ...others] = simulate("finish", { review: '{"verdict":"PASS"}' });
  assert.equal(merge.action, "pr merge");
  assert.equal(merge.args[merge.args.indexOf("--match-head-commit") + 1], sha);
  assert.deepEqual(verify.args.slice(0, 3), ["workflow", "run", "verify.yml"]);
  assert.deepEqual(others, []);
});

test("模擬:通過但有小問題時,合併後留言列出", () => {
  const review = '{"verdict":"PASS","findings":[{"severity":"低","file":"a.go","problem":"可以更清楚"}]}';
  assert.deepEqual(actions({ review }), ["pr merge", "workflow run", "pr comment"]);
});

test("模擬:驗證期間主分支又前進時,不合併並重新開始", () => {
  const calls = simulate("finish", { review: '{"verdict":"PASS"}', mainNow: "newer" });
  assert.deepEqual(calls.map((call) => call.args.slice(0, 3)), [["workflow", "run", "auto-merge.yml"]]);
  assert.ok(calls[0].args.includes("pr=7"));
});

test("模擬:其他情況都不會合併", () => {
  const PASS = '{"verdict":"PASS"}';
  assert.deepEqual(actions({ review: '{"verdict":"FAIL","summary":"有錯"}' }), ["pr comment"]);
  assert.deepEqual(actions({ review: '{"verdict":"PASS","findings":[{"severity":"高","file":"a","problem":"b"}]}' }), ["pr comment"]);
  assert.deepEqual(actions({ review: "" }), ["pr comment"]);
  assert.deepEqual(actions({ review: PASS, base: "" }), [], "沒有驗證紀錄時停止,不可一直重跑");
  assert.deepEqual(actions({ review: PASS, paths: ["flow/hooks/guard.mjs"] }), []);
  assert.deepEqual(actions({ review: PASS, paths: manyFiles(10, "removed") }), []);
  assert.deepEqual(actions({ review: PASS, change: { head: { sha: "newer", repo: { full_name: "me/x" } } } }), []);
  assert.deepEqual(actions({ review: PASS, change: { labels: [{ name: "hold" }] } }), []);
  assert.deepEqual(actions({ review: PASS, change: { base: { ref: "dev", repo: { default_branch: "main", full_name: "me/x" } } } }), []);
});

test("模擬:檢查階段只留言,不合併", () => {
  assert.deepEqual(simulate("check"), []);
  const [comment] = simulate("check", { paths: ["CLAUDE.md"] });
  assert.equal(comment.action, "pr comment");
  assert.match(comment.input, /需要你看過/);
  const [deleted] = simulate("check", { paths: manyFiles(10, "removed") });
  assert.match(deleted.input, /需要你看過[^]*刪除 10 個檔案/);
});
