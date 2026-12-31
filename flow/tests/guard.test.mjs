// 執行:node --test "flow/tests/*.test.mjs"
import assert from "node:assert/strict";
import { execFileSync, spawnSync } from "node:child_process";
import { mkdirSync, mkdtempSync, readFileSync, rmSync, symlinkSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { after, before, test } from "node:test";
import { fileURLToPath } from "node:url";
import { decide } from "../hooks/inspect.mjs";

const guard = fileURLToPath(new URL("../hooks/guard.mjs", import.meta.url));
let root;
let work; // 目前在工作分支 feature 的專案
let main; // 目前在 main 的專案
let temp; // 測試時的系統暫存資料夾。上面兩個專案要在它外面,才像使用者真正的專案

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
  mkdirSync(join(work, "src"));
  mkdirSync(join(work, "sub"));
  temp = join(root, "temp");
  mkdirSync(temp);
  for (const name of ["TMPDIR", "TEMP", "TMP"]) process.env[name] = temp;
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

table("觸發驗證流程只會執行測試,不用問", "pass", [
  "gh workflow run verify.yml --ref feature",
  "gh workflow run verify.yml -R me/x",
  "gh -R me/x workflow run verify",
  "timeout 30 gh workflow run verify.yml",
  "gh api -X POST repos/me/x/actions/workflows/verify.yml/dispatches -f ref=feature",
  "gh api repos/me/x/actions/workflows/verify.yaml/dispatches -f ref=feature",
  'R=repos/me/x; for i in 1 2 3; do gh api -X POST "$R/actions/workflows/verify.yml/dispatches" -f ref=feature -f "inputs[base]=$BASE"; done',
]);
table("看起來只是觸發驗證但沒寫清楚,請 Claude 重寫,不拿去問人", "deny", [
  "w=verify.yml; for w in deploy.yml release.yml; do gh workflow run $w; done",
  "w=verify.yml; timeout 30 gh workflow run $w",
  'w=verify.yml; bash -c "gh workflow run $w"',
  "gh workflow run --ref feature verify.yml",
  "gh workflow run -r verify.yml deploy.yml",
  'P=repos/me/x/actions/workflows/verify.yml/dispatches; gh api -X POST "$P"',
]);
table("觸發其他流程仍然要問", "ask", [
  "gh workflow run deploy.yml",
  "gh workflow run deploy.yml -r verify.yml",
  "gh workflow run verify-deploy.yml",
  'gh workflow run "$WORKFLOW"',
  "gh workflow run",
  "gh api -X POST repos/me/x/actions/workflows/deploy.yml/dispatches -f ref=main",
  "gh api -X POST repos/me/x/actions/workflows/deploy.yml/dispatches -f note=/actions/workflows/verify.yml/dispatches",
  "gh api -X POST 'repos/me/x/actions/workflows/deploy.yml/dispatches#/actions/workflows/verify.yml/dispatches'",
  "gh api -X PUT repos/me/x/actions/workflows/verify.yml/disable",
  "curl -X POST https://api.github.com/repos/me/x/actions/workflows/verify.yml/dispatches https://api.github.com/repos/me/x/actions/workflows/deploy.yml/dispatches",
]);

const DISCARDS = ["checkout -q .", "restore .", "reset --hard HEAD", "clean -fdx", "checkout -f feature", "branch -D old", "stash clear"];
const slashes = (path) => path.replaceAll("\\", "/");
const bashPath = (path) => slashes(path).replace(/^([A-Z]):/i, (_, d) => `/${d.toLowerCase()}`);

function cloneTo(dir) {
  git(root, "clone", "-q", work, dir);
  return dir;
}

test("用完整路徑指定暫存資料夾裡的獨立副本,捨棄修改不用問", () => {
  const copy = slashes(cloneTo(join(temp, "exact")));
  for (const discard of DISCARDS) {
    assert.equal(check(`git -C ${copy} ${discard}`), "pass", discard);
    assert.equal(check(`git -C "${copy}" ${discard}; ls`, { tool: "PowerShell" }), "pass", discard);
  }
  assert.equal(check(`cd sub && timeout 5 git -C ${copy} checkout .`), "pass", "位置和前面的 cd 無關");
  assert.equal(check(`git -C "${slashes(cloneTo(join(temp, "copy (2)")))}" checkout .`), "pass", "名稱有括號");
  assert.equal(check(`git clone -q . ${copy}-new && git -C ${copy}-new checkout .`), "deny", "同一個指令裡才建立,請 Claude 分成兩次");
  // 暫存資料夾的設定常是連結或 Windows 的短檔名,git 回報的則是實際路徑
  const link = join(root, "temp-link");
  symlinkSync(temp, link, "junction");
  const names = ["TMPDIR", "TEMP", "TMP"];
  try {
    for (const name of names) process.env[name] = link;
    assert.equal(check(`git -C ${copy} checkout .`), "pass", "經由連結");
  } finally {
    for (const name of names) process.env[name] = temp;
  }
  assert.equal(check(`git -C ${copy} push origin main`), "deny", "推送的規則不變");
});

test("用完整路徑指定使用者的專案,捨棄修改要問", () => {
  for (const discard of DISCARDS) assert.equal(check(`git -C "${slashes(work)}" ${discard}`, { cwd: temp }), "ask", discard);
  assert.equal(check(`git -C "${slashes(cloneTo(join(root, "project (2)")))}" checkout .`), "ask", "名稱有括號");
  assert.equal(check(`git -C "${slashes(root)}/missing" checkout .`), "ask", "不存在");
  if (process.platform === "win32") assert.equal(check("git -C //wsl.localhost/Ubuntu/home/u/p checkout ."), "ask", "網路路徑");
});

test("和原本的專案共用 .git,或工作資料夾在外面,都不算獨立副本", () => {
  const linked = join(temp, "linked");
  git(work, "worktree", "add", "-q", linked);
  const outside = join(root, "outside"); // .git 在暫存資料夾裡,工作資料夾在外面
  git(cloneTo(join(temp, "store")), "worktree", "add", "-q", outside);
  const redirected = cloneTo(join(temp, "redirected")); // 設定成改別的資料夾
  git(redirected, "config", "core.worktree", work);
  git(root, "init", "-q", temp); // 暫存資料夾本身是 repo:清理會刪到別人的檔案
  try {
    for (const dir of [linked, outside, redirected, temp]) {
      for (const discard of DISCARDS) assert.equal(check(`git -C "${slashes(dir)}" ${discard}`), "ask", `${dir} ${discard}`);
    }
  } finally {
    rmSync(join(temp, ".git"), { recursive: true, force: true });
  }
});

test("位置只是推測時絕不放行", () => {
  const copy = cloneTo(join(temp, "guess"));
  const [there, here] = [bashPath(copy), bashPath(work)];
  const bash = [
    // cd 在背景、管線、群組、函式或條件裡,不影響後面的指令
    `cd ${there} && npm start &\nsleep 2\ngit checkout .`,
    `{ cd ${there} && npm test; } 2>&1 | tail -5; git reset --hard`,
    `cd ${there} | cat; git clean -fd`,
    `f() { cd ${there}; }; git checkout .`,
    `[ -f nope ] && cd ${there}; git checkout .`,
    // 另外指定了別的專案
    `git --git-dir=${here}/.git -C ${there} stash clear`,
    `git --work-tree=${here} -C ${slashes(copy)} checkout .`,
    `git -C ${slashes(copy)} --work-tree ${here} checkout .`,
    `git -C ${slashes(copy)} -c core.worktree=${here} checkout .`,
    `git -C ${slashes(copy)} -C ${here} checkout .`,
    `GIT_DIR=${here}/.git git -C ${slashes(copy)} branch -D old`,
    `export GIT_WORK_TREE=${here}; git -C ${slashes(copy)} checkout .`,
    `git_dir=${here}/.git git -C ${slashes(copy)} stash clear`,
    // 變數可能不是推測的值
    `S=${slashes(copy)}; for S in ${here}; do git -C $S checkout .; done`,
    `S=${slashes(copy)}; for S in ${here}; do timeout 5 git -C $S checkout .; done`,
    `S=${slashes(copy)}; for S in ${here}; do bash -c "git -C $S checkout ."; done`,
    `git -C ${slashes(temp)}/gues? checkout .`,
    // 一般的 cd
    `cd ${there} && git checkout .`,
    `S=${bashPath(temp)}; cd $S/guess && git status\ngit checkout -q . ; rm -f out.txt`,
  ];
  for (const command of bash) assert.notEqual(check(command), "pass", command);
  for (const command of ["git checkout .", "git reset --hard"]) assert.equal(check(command, { cwd: copy }), "deny", "沒寫位置,請 Claude 寫清楚");
  // 相對路徑要看指令在哪裡執行,不能從把關程式自己的位置去找
  const before = process.cwd();
  process.chdir(temp);
  try {
    assert.notEqual(check("git -C guess checkout ."), "pass");
  } finally {
    process.chdir(before);
  }
  assert.equal(check('cd "$UNKNOWN" && git checkout .'), "deny", "不知道在哪");
  const windows = [
    "cd /tmp/guess; git checkout .", // PowerShell 沒有 /tmp,cd 會失敗,接著在原本的專案執行
    "git -C /tmp/guess checkout .",
    `cmd /c "cd ${copy} && git checkout ."`,
    `Start-Job { cd ${copy}; npm start }; git checkout .`,
    `$env:GIT_DIR = '${work}/.git'; git -C ${slashes(copy)} checkout .`,
  ];
  if (process.platform === "win32") for (const command of windows) assert.notEqual(check(command, { tool: "PowerShell" }), "pass", command);
  const code = `execSync("git -C ${slashes(copy)} checkout .", { env: { GIT_DIR: other } })`;
  assert.notEqual(decide({ tool_name: "mcp__x__ctx_execute", tool_input: { language: "javascript", code }, cwd: work }), null);
});

test("要詢問時一定附中文用意,沒寫就退回去重寫", () => {
  const run = (tool_name, tool_input) => {
    const { stdout } = spawnSync(process.execPath, [guard], { input: JSON.stringify({ tool_name, tool_input, cwd: work }), encoding: "utf8" });
    return stdout && JSON.parse(stdout).hookSpecificOutput;
  };
  const command = "gh pr merge 12";
  for (const description of [undefined, "", "Merge the pull request", "合併 PR", 5]) {
    const result = run("Bash", { command, description });
    assert.equal(result.permissionDecision, "deny", String(description));
    assert.match(result.permissionDecisionReason, /合併 PR 由使用者決定.*繁體中文/);
  }
  for (const tool of ["Bash", "PowerShell"]) {
    const result = run(tool, { command, description: "把驗證加速的修改合併進 main。" });
    assert.equal(result.permissionDecision, "ask");
    assert.equal(result.permissionDecisionReason, "[flow 把關] 用意:把驗證加速的修改合併進 main。要先問你,因為合併 PR 由使用者決定");
  }
  assert.match(run("mcp__x__ctx_execute", { language: "shell", code: command }).permissionDecisionReason, /改用 Bash/);
  assert.equal(run("mcp__github__merge_pull_request", { pullNumber: 3 }).permissionDecision, "ask", "沒有指令的工具照舊直接問");
  // 本來就擋下或放行的,不看說明
  assert.match(run("Bash", { command: "git push -f", description: "Force push" }).permissionDecisionReason, /不可強制推送/);
  assert.equal(run("Bash", { command: "git status", description: "Show status" }), "");
});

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
  assert.equal(run({ language: "python", code: 'subprocess.run(["git", "push", "origin", "main"])' }), "deny");
  assert.equal(run({ language: "python", code: "print(1)" }), "pass");
  assert.equal(run({ language: "javascript", code: 'spawnSync("git", ["push", "origin", "main"])' }), "deny");
  assert.equal(run({ language: "javascript", code: "execSync(`git push origin ${branch}`)" }), "ask");
  assert.equal(run({ language: "javascript", code: 'execSync("gh pr merge 3")' }), "ask");
  assert.equal(run({ language: "javascript", code: 'for (const l of sh("git status -s")) result.push(l)' }), "pass");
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

test("比對規則只觸發需要檢查的工具", () => {
  const hooks = JSON.parse(readFileSync(new URL("../hooks/hooks.json", import.meta.url), "utf8"));
  // Claude Code 用正規表示式比對,名稱裡任何位置符合都算,而且工具的舊名稱也會拿來比
  const fires = (name) => hooks.hooks.PreToolUse.some(({ matcher }) => new RegExp(matcher).test(name));
  const checked = [
    "Bash",
    "PowerShell",
    // MCP 伺服器也可能提供 shell 工具
    "mcp__claude-code__Bash",
    "mcp__windows-mcp__PowerShell",
    "mcp__PowerShell__run",
    "mcp__x__ctx_execute",
    "mcp__x__ctx_batch",
    "mcp__terminal__run_in_terminal",
    "mcp__github__merge_pull_request",
    "mcp__github__pull_request_review_write",
    "mcp__github__enable_pr_auto_merge",
    "mcp__github__push_files",
    "mcp__github__create_or_update_file",
    "mcp__github__delete_file",
  ];
  for (const name of checked) assert.equal(fires(name), true, name);
  // KillShell 與 KillBash 是 TaskStop 的舊名稱
  for (const name of ["TaskStop", "KillShell", "KillBash", "BashOutput", "Read"]) assert.equal(fires(name), false, name);
});

test("停止背景工作放行;缺少 command 的 shell 工具仍然擋下", () => {
  const run = (tool_name) => {
    const input = JSON.stringify({ hook_event_name: "PreToolUse", tool_name, tool_input: { task_id: "x" }, cwd: work });
    return spawnSync(process.execPath, [guard], { input, encoding: "utf8" });
  };
  assert.equal(run("TaskStop").status, 0);
  assert.equal(run("TaskStop").stdout, "");
  for (const tool of ["Bash", "PowerShell", "mcp__terminal__run_in_terminal"]) {
    assert.equal(JSON.parse(run(tool).stdout).hookSpecificOutput.permissionDecision, "deny", tool);
  }
});

// ---------------------------------------------------------------------------
// 以下來自獨立審查找到的漏洞與誤判
// ---------------------------------------------------------------------------

table("gh api 的各種合併與修改寫法", "ask", [
  'gh api --method PUT -H "Accept: application/vnd.github+json" /repos/o/r/pulls/3/merge',
  "gh api /repos/o/r/pulls/3/merge -X PUT",
  "gh api -XPUT repos/o/r/pulls/3/merge",
  "gh api repos/o/r/merges -f base=main -f head=feature",
  "gh api repos/o/r/pulls/3/reviews -f event=APPROVE",
  "gh api -X PATCH repos/o/r/git/refs/heads/main -f sha=abc -F force=true",
  "gh api -X PUT repos/o/r/branches/main/protection --input rule.json",
  "gh api graphql -f query='mutation { mergePullRequest(input: {}) { clientMutationId } }'",
  "gh pr review 3 --approve",
  "gh secret remove TOKEN",
  "gh gist create note.md",
]);
table("gh 的日常操作不受影響", "pass", [
  "gh api repos/o/r/pulls",
  "gh api repos/o/r/pulls -f title=x -f head=feature -f base=main",
  "gh api repos/o/r/issues/3/comments -f body='請看 /merge 的說明'",
  "gh api graphql -f query='query { viewer { login } }'",
  "gh pr review 3 --comment -b ok",
  "gh pr close 3",
]);
table("關閉 PR 時刪除遠端分支要擋下", "deny", ["gh pr close 12 --delete-branch", "gh pr close 12 -d"]);

test("不知道會推到哪裡時要詢問,不可放行", () => {
  assert.equal(check("git push", { cwd: root }), "ask", "不是 Git 專案");
  assert.equal(check("git clone https://example.com/x.git fresh && cd fresh && git commit -m a && git push"), "ask");
  assert.equal(check("git clone https://example.com/x.git fresh && cd fresh && git switch -c topic && git push -u origin HEAD"), "pass");
  assert.equal(check("cd /usr/src/app && git push"), "ask");
});

table("變數的預設值也算無法判斷", "ask", ['git push origin "${BRANCH:-main}"', "git push origin HEAD:$TARGET", 'git checkout "$B" && git push']);
table("看得懂同一行指令裡設定的變數", "deny", ['B=main; git checkout "$B" && git push', "B=main; git push origin $B", "T=main && git push origin HEAD:${T}"]);
table("變數是目前分支時照常放行", "pass", [
  'BRANCH=$(git branch --show-current); git push -u origin "$BRANCH"',
  'BRANCH=`git branch --show-current` && git push -u origin "$BRANCH"',
  "gh pr checkout 5 && git merge origin/main && git push",
]);
table("人在主分支時,用各種方式指到目前分支", "deny", ['B=$(git branch --show-current); git push origin "$B"', "git push origin HEAD:refs/heads/$(git branch --show-current)"], () => ({ cwd: main }));
table("其他程式與工具", "deny", [
  "python -c \"import subprocess; subprocess.run(['git','push','origin','main'])\"",
  "node -e 'require(`child_process`).execSync(`git push -f`)'",
  "python - <<'EOF'\nimport os\nos.system('git push origin main')\nEOF",
  "git subtree push --prefix=docs origin main",
  "python - <<'EOF'\nimport subprocess\ncmd = ['git', 'push', 'origin', 'main']\nsubprocess.run(cmd, check=True)\nEOF",
]);
table("直接呼叫 GitHub API 合併", "ask", [
  "curl -X PUT -H 'Authorization: Bearer x' https://api.github.com/repos/o/r/pulls/5/merge",
  "curl -d '{\"base\":\"main\"}' https://api.github.com/repos/o/r/merges",
  "gh pr review 5 -ab LGTM",
]);
table("讀取與回覆不受影響", "pass", [
  "curl -s https://api.github.com/repos/o/r/pulls/5",
  "curl -X POST -d @body.json https://example.com/api",
  "curl -G -d state=open https://api.github.com/repos/o/r/pulls",
  'echo "$constructor $toString"',
  "gh api graphql -f query='mutation { resolveReviewThread(input: {threadId: \"x\"}) { thread { id } } }'",
  "python - <<'EOF'\nprint('git push origin main 的說明')\nEOF",
  "python - <<'EOF'\nopen('a.md','w').write(\"\"\"\ngit push origin main\n\"\"\")\nEOF",
  "node scripts/verify.mjs",
]);
table("來源是變數但目標明確時照常判斷", "pass", ['git push origin "${SRC:-x}:feature"']);

table("在資料夾與分支之間切換", "deny", [
  "pushd ../main && git push",
  "cd ../main && cd - && cd ../main && git push",
  "git switch - && git push", // work 的前一個分支是 main
  "git switch main && cd . && git push",
  "mkdir -p sub; git switch main && cd sub && git push",
  "git branch -M main && git push",
]);
table("切換後又回到工作分支", "pass", [
  "pushd ../main && git pull && popd && git push",
  "cd ../main && git pull && cd - && git push",
  "git switch main && git pull --ff-only && git switch - && git push",
  "git switch main && git pull --ff-only && git switch - && git merge main && git push",
  "git checkout main README.md && git commit -m x && git push",
]);
table("在主分支上跟上遠端不算合併", "pass", ["git merge --ff-only origin/main", "git merge @{u}", "git pull", "git pull origin main"], () => ({ cwd: main }));
table("在主分支上合併別的分支要詢問", "ask", ["git pull origin feature", "git merge origin/feature"], () => ({ cwd: main }));

table("捨棄整個資料夾要詢問,單一檔案不問", "ask", ["git checkout -- src/", "git checkout main .", "git restore '*.go'", "git checkout HEAD -- src/"]);
table("還原單一檔案不問", "pass", ["git checkout -- src/app.js", "git restore src/app.js", "git restore --source main src/app.js"]);

table("間接執行", "deny", [
  'echo "git push origin main" | bash',
  "cat <<'EOF' | bash\ngit push origin main\nEOF",
  "wsl git push origin main",
  "git submodule foreach 'git push origin main'",
  'bash -euo pipefail -c "git push origin main"',
  'cmd /c "cd /d ..\\main && git push"',
  '"$GIT" push origin main',
]);
table("特殊寫法的 heredoc 不會誤判", "pass", ["cat > a.md <<'END OF FILE'\ngit push origin main\nEND OF FILE", "bash build.sh -c 'git push origin main'"]);

test("擋下優先於詢問", () => {
  assert.equal(check("git reset --hard && git push -f"), "deny");
});

table(
  "PowerShell 的其他寫法",
  "deny",
  [
    "Push-Location ..\\main; git push; Pop-Location",
    "Start-Process git -ArgumentList @('push','origin','main')",
    "Start-Process git -ArgumentList 'push origin main' -WindowStyle Hidden -Wait",
    "Start-Process powershell -ArgumentList '-NoProfile', '-Command', 'git push origin main'",
    "[string]$o = git push origin main",
    "$b = 'main'; git push origin $b",
    "$out=git push origin main",
    "$log += git push origin main",
    "& $git push origin main",
    "'git push origin main' | iex",
    '$message = @"\n$(git push origin main)\n"@',
    "pwsh -NoProfile -ExecutionPolicy Bypass -Command git push origin main",
  ],
  () => ({ tool: "PowerShell" }),
);
table(
  "PowerShell 的其他日常寫法",
  "pass",
  ["pwsh -File deploy.ps1 -Environment prod", "<# git push origin main #> Get-Date", "Push-Location ..\\main; git pull; Pop-Location; git push"],
  () => ({ tool: "PowerShell" }),
);

table("PowerShell 不加 $ 的括號", "deny", ["git push origin (git branch --show-current)", "git push -u origin (git rev-parse --abbrev-ref HEAD)"], () => ({ tool: "PowerShell", cwd: main }));
table("PowerShell 推送目前的工作分支", "pass", ["git push -u origin (git branch --show-current)", "$b = git branch --show-current; git push -u origin $b"], () => ({ tool: "PowerShell" }));

test("會合併或直接改主分支的工具", () => {
  const run = (tool_name, tool_input) => decide({ tool_name, tool_input, cwd: work })?.decision ?? "pass";
  assert.equal(run("mcp__github__merge_pull_request", { pullNumber: 3 }), "ask");
  assert.equal(run("mcp__ccd_pr__set_auto_merge", { enabled: true }), "ask");
  assert.equal(run("mcp__ccd_pr__set_auto_merge", { enabled: false }), "pass");
  assert.equal(run("mcp__github__enable_pr_auto_merge", {}), "ask");
  assert.equal(run("mcp__github__disable_pr_auto_merge", {}), "pass");
  assert.equal(run("mcp__github__pull_request_review_write", { event: "APPROVE" }), "ask");
  assert.equal(run("mcp__github__pull_request_review_write", { event: "COMMENT" }), "pass");
  assert.equal(run("mcp__github__push_files", { branch: "main" }), "deny");
  assert.equal(run("mcp__github__push_files", { branch: "feature" }), "pass");
  assert.equal(run("mcp__terminal__run_in_terminal", { command: "git push origin main" }), "deny");
  assert.equal(run("mcp__terminal__run_in_terminal", { command: "git push", tab_id: "1" }), "ask");
});

test("經由資料夾連結啟動時一樣會檢查", () => {
  const link = join(root, "linked-hooks");
  symlinkSync(join(guard, ".."), link, "junction");
  const input = JSON.stringify({ tool_name: "Bash", tool_input: { command: "git push -f" }, cwd: work });
  const result = spawnSync(process.execPath, [join(link, "guard.mjs")], { input, encoding: "utf8" });
  assert.equal(JSON.parse(result.stdout).hookSpecificOutput.permissionDecision, "deny");
});
