// 執行:node --test "flow/tests/*.test.mjs"
import assert from "node:assert/strict";
import { execFileSync, spawnSync } from "node:child_process";
import { mkdtempSync, rmSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { after, before, test } from "node:test";
import { fileURLToPath } from "node:url";
import { decide } from "../hooks/guard.mjs";

const guard = fileURLToPath(new URL("../hooks/guard.mjs", import.meta.url));
let root;
let work; // 目前在工作分支 feature 的專案
let main; // 目前在 main 的專案

const git = (cwd, ...args) => execFileSync("git", args, { cwd, stdio: "pipe" });

before(() => {
  root = mkdtempSync(join(tmpdir(), "flow-guard-"));
  for (const [name, branch] of [["work", "feature"], ["main", "main"]]) {
    const dir = join(root, name);
    git(root, "init", "-q", "-b", "main", dir);
    git(dir, "-c", "user.name=t", "-c", "user.email=t@example.com", "commit", "-q", "--allow-empty", "-m", "init");
    if (branch !== "main") git(dir, "switch", "-q", "-c", branch);
  }
  work = join(root, "work");
  main = join(root, "main");
});
after(() => rmSync(root, { recursive: true, force: true }));

const check = (command, { cwd = work, tool = "Bash" } = {}) =>
  decide({ tool_name: tool, tool_input: { command }, cwd })?.decision ?? "pass";

function table(name, expected, commands, options) {
  test(name, async (t) => {
    for (const command of commands) {
      await t.test(command.replaceAll("\n", "⏎"), () => assert.equal(check(command, options?.()), expected));
    }
  });
}

table("推到主分支要擋下", "deny", [
  "git push origin main",
  "git push origin master",
  "git push -u origin main",
  "git push origin HEAD:main",
  "git push origin feature:refs/heads/main",
  "git push origin feature main",
  "git push --all origin",
  "git push origin :",
  "git -C . push origin main",
  "git -c user.name=x push origin main",
  "git --no-pager push origin main",
  "cd sub && git push origin main",
  "npm test; git push origin main",
  "npm test || git push origin main",
  "git push origin main 2>&1 | tail -5",
  "git push origin main > /dev/null",
  'git push origin "main"',
  "git push origin 'main'",
  "git push \\\n  origin main",
  "GIT_SSH_COMMAND='ssh -i k' git push origin main",
  "sudo -u me git push origin main",
  "timeout 60 git push origin main",
  "if true; then git push origin main; fi",
  "(git push origin main)",
  "{ git push origin main; }",
  "echo $(git push origin main)",
  "echo `git push origin main`",
  'echo "結果 $(git push origin main)"',
  'bash -c "git push origin main"',
  "bash -lc 'cd x && git push origin main'",
  "bash <<'EOF'\ngit push origin main\nEOF",
  'bash <<< "git push origin main"',
  "cat <<EOF\n$(git push origin main)\nEOF",
  'eval "git push origin main"',
  "/usr/bin/git push origin main",
  '"C:\\Program Files\\Git\\cmd\\git.exe" push origin main',
  "git switch main && git push",
  "git checkout main && git push origin HEAD",
  "powershell -Command \"git push origin main\"",
  "cmd //c git push origin main",
]);

table("強制推送與刪除遠端分支要擋下", "deny", [
  "git push --force",
  "git push -f origin feature",
  "git push -uf origin feature",
  "git push --force-with-lease origin feature",
  "git push --forc origin feature",
  "git push origin +feature",
  "git push --mirror",
  "git push --delete origin old",
  "git push -d origin old",
  "git push origin :old",
  "gh repo delete me/x --yes",
]);

table("要由使用者決定的動作會詢問", "ask", [
  "git reset --hard HEAD~1",
  "git clean -fd",
  "git clean -xdf",
  "git checkout .",
  "git checkout -- .",
  "git checkout -f other",
  "git restore .",
  "git restore --staged --worktree .",
  "git branch -D old",
  "git stash drop",
  "git stash clear",
  "gh pr merge 12 --squash",
  "gh -R me/x pr merge 12",
  "gh release create v1",
  "gh secret set TOKEN",
  "gh api -X PUT repos/me/x/pulls/3/merge",
  "gh api --method=DELETE repos/me/x/git/refs/heads/y",
  'git push origin "$BRANCH"',
  "echo main | xargs git push origin",
  "cd $DIR && git push",
  "git -c alias.p=push p origin main",
  "powershell -EncodedCommand ZwBpAHQA",
]);

table("日常指令不受影響", "pass", [
  "git status",
  "git push",
  "git push origin feature",
  "git push -u origin feature",
  "git push -u origin HEAD",
  "git push -u origin $(git branch --show-current)",
  "git push --follow-tags origin feature",
  "git push --dry-run origin main",
  "git push origin feature/main",
  "git push origin main:feature",
  "git push --tags",
  "git commit -m 'git push origin main'",
  'git commit -m "說明 git push --force 的風險"',
  "git commit -m \"$(cat <<'EOF'\nfix: 修正說明\n\ngit push origin main\ngit reset --hard\nEOF\n)\"",
  "cat > note.md <<'EOF'\ngit push origin main\nEOF",
  "echo git push origin main",
  "grep -r 'git push origin main' docs",
  "# git push origin main",
  "ls # git push origin main",
  "git log --grep='git push -f'",
  "git reset --soft HEAD~1",
  "git reset HEAD file.go",
  "git clean -n",
  "git clean -nfd",
  "git restore --staged .",
  "git checkout feature",
  "git switch -c new",
  "git branch -d merged",
  "git stash",
  "git stash pop",
  "git merge main",
  "gh pr create --fill",
  "gh pr view 12",
  "gh api repos/me/x/pulls/3/merge",
  "go test ./...",
  "npm run build && go build ./cmd/server",
  "",
]);

table("人在主分支時,沒寫目標的推送要擋下", "deny", ["git push", "git push origin", "git push origin 2>&1", "git push origin HEAD", "git push origin @"], () => ({ cwd: main }));
table("人在主分支時,合併要詢問", "ask", ["git merge feature"], () => ({ cwd: main }));
table("人在主分支時,先切分支再推就放行", "pass", ["git switch -c feature && git push -u origin HEAD", "git merge --abort"], () => ({ cwd: main }));

test("會跟著 cd 與 -C 判斷實際的專案", () => {
  const posix = main.replaceAll("\\", "/").replace(/^([A-Z]):/i, (_, d) => `/${d.toLowerCase()}`);
  assert.equal(check(`cd "${posix}" && git push`), "deny");
  assert.equal(check(`git -C "${posix}" push`), "deny");
  assert.equal(check("cd ../main && git push"), "deny");
  assert.equal(check("(cd ../main && ls) && git push"), "pass", "子 shell 裡的 cd 不影響外面");
});

test("工作分支若設定成推到 main,沒寫目標也要擋下", () => {
  const dir = join(root, "tracking");
  git(root, "clone", "-q", main, dir);
  git(dir, "switch", "-q", "-c", "topic", "--track", "origin/main");
  assert.equal(check("git push", { cwd: dir }), "pass", "預設設定下 git 會拒絕,不會推到 main");
  git(dir, "config", "push.default", "upstream");
  assert.equal(check("git push", { cwd: dir }), "deny");
});

test("遠端預設分支不叫 main 也要擋下", () => {
  const source = join(root, "trunk-source");
  git(root, "init", "-q", "-b", "trunk", source);
  git(source, "-c", "user.name=t", "-c", "user.email=t@example.com", "commit", "-q", "--allow-empty", "-m", "init");
  const dir = join(root, "trunk-clone");
  git(root, "clone", "-q", source, dir);
  assert.equal(check("git push origin trunk", { cwd: dir }), "deny");
});

table(
  "PowerShell 寫法",
  "deny",
  [
    "git push origin main",
    "& git push origin main",
    "& 'C:\\Program Files\\Git\\cmd\\git.exe' push origin main",
    "git push `\n  origin main",
    "if ($ok) {git push origin main}",
    "$out = git push origin main",
    "$out = $(git push origin main)",
    "Start-Process git -ArgumentList 'push origin main' -Wait",
    "Start-Process git -ArgumentList 'push','origin','main'",
    "Invoke-Expression 'git push origin main'",
    "Set-Location ..\\main; git push",
    "git push origin main 2>$null",
  ],
  () => ({ tool: "PowerShell" }),
);
table(
  "PowerShell 日常指令不受影響",
  "pass",
  ["git commit -m @'\nfix\n\ngit push origin main\n'@", 'Write-Output "git push origin main"', "git push -u origin feature", "Get-ChildItem | Select-Object Name", "Remove-Item 'C:\\tmp\\x'"],
  () => ({ tool: "PowerShell" }),
);

test("context-mode 外掛的執行工具也會檢查", () => {
  const run = (tool_input) => decide({ tool_name: "mcp__x__ctx_execute", tool_input, cwd: work })?.decision ?? "pass";
  assert.equal(run({ language: "shell", code: "git push origin main" }), "deny");
  assert.equal(run({ language: "powershell", code: "& git push origin main" }), "deny");
  assert.equal(run({ commands: ["git status", "git push -f"], queries: ["x"] }), "deny");
  assert.equal(run({ language: "python", code: 'subprocess.run(["git", "push", "origin", "main"])' }), "ask");
  assert.equal(run({ language: "python", code: "print(1)" }), "pass");
});

test("實際以子程序執行:輸出格式正確,輸入異常時擋下", () => {
  const run = (input) => spawnSync(process.execPath, [guard], { input, encoding: "utf8" });
  const decision = (result) => JSON.parse(result.stdout).hookSpecificOutput.permissionDecision;

  const blocked = run(JSON.stringify({ tool_name: "Bash", tool_input: { command: "git push -f" }, cwd: work }));
  assert.equal(blocked.status, 0);
  assert.equal(decision(blocked), "deny");

  const allowed = run(JSON.stringify({ tool_name: "Bash", tool_input: { command: "ls" }, cwd: work }));
  assert.equal(allowed.status, 0);
  assert.equal(allowed.stdout, "");

  for (const bad of ["", "不是 JSON", "null", "{}", '{"tool_input":{"command":5}}', '{"tool_input":{"commands":[]}}']) {
    const result = run(bad);
    assert.equal(result.status, 0, bad);
    assert.equal(decision(result), "deny", bad);
  }
});
