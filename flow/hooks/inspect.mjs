// 判斷 Claude 要執行的指令會不會造成難以挽回的結果。只看 git、gh 與能合併 PR 的工具:
//   deny  直接擋下(強制推送、推到主分支、刪除遠端分支…)
//   ask   跳出詢問,由使用者決定(合併 PR、捨棄整個資料夾的修改…);一定附上中文用意,見 withPurpose
//   null  不表示意見,照原本的權限流程走
//
// 這是護欄,不是安全邊界:寫在腳本檔裡的指令看不到,最後一關仍要靠 GitHub 的分支保護。
import { execFileSync } from "node:child_process";
import { existsSync, realpathSync, statSync } from "node:fs";
import { homedir, tmpdir } from "node:os";
import { isAbsolute, resolve, sep } from "node:path";
import { CLOSE, OPEN, parse } from "./parse.mjs";

const MAIN_BRANCHES = ["main", "master"];
const SHELLS = ["bash", "sh", "zsh", "dash", "ksh"];
const POWERSHELLS = ["powershell", "pwsh"];
const EVALS = ["eval", "iex", "invoke-expression"];
const PRINTERS = ["echo", "printf", "write-output", "write-host"];
const START_PROCESS = ["start-process", "saps", "start"];
const WRAPPERS = ["sudo", "doas", "env", "command", "exec", "nohup", "nice", "timeout", "time", "xargs", "stdbuf", "winpty", "builtin", "wsl"];
const KEYWORDS = ["if", "then", "else", "elif", "do", "while", "until", "!", "{", "}"];
const INTERPRETERS = ["python", "python3", "py", "node", "bun", "deno", "ruby", "perl", "php"];
const HTTP_CLIENTS = ["curl", "wget", "invoke-restmethod", "irm", "invoke-webrequest", "iwr"];
const TOOLS = ["git", "gh", "cmd", ...SHELLS, ...POWERSHELLS, ...EVALS, ...INTERPRETERS, ...HTTP_CLIENTS];

// 依這套流程的約定,名稱是 verify 的 GitHub 流程只執行測試,不部署也不改資料。路徑裡有 # 時,實際送出的是 # 前面那一段
const VERIFY = /^verify(\.ya?ml)?$/;
const VERIFY_API = /^[^#?]*\/actions\/workflows\/verify(\.ya?ml)?\/dispatches$/;

// 這些變數會讓 git 改到別的專案。Windows 的環境變數不分大小寫
const GIT_REDIRECT = /\bGIT_(DIR|WORK_TREE|COMMON_DIR|INDEX_FILE|OBJECT_DIRECTORY|CONFIG)/i;

const deny = (reason) => ({ decision: "deny", reason });
const ask = (reason) => ({ decision: "ask", reason });

// 這個值要執行後才知道(變數、萬用字元、巢狀指令)
const isDynamic = (word) => /[$`*?{(]/.test(word);

// 「目前分支」的常見寫法,包含 PowerShell 不加 $ 的括號
const CURRENT_BRANCH = "git (?:branch --show-current|rev-parse --abbrev-ref HEAD|symbolic-ref --short HEAD)";
const ASKS_CURRENT = new RegExp(`\\$?\\(\\s*${CURRENT_BRANCH}\\s*\\)|\`\\s*${CURRENT_BRANCH}\\s*\``);

const toolName = (word) =>
  word
    .replaceAll("\\", "/")
    .split("/")
    .pop()
    .toLowerCase()
    .replace(/\.(exe|cmd|bat)$/, "");

export function decide({ tool_name: tool = "", tool_input: input = {}, cwd = process.cwd() }) {
  // 停止背景工作不會執行指令。hooks.json 的比對規則本來就不會叫到它,這裡是第二道保險
  if (tool === "TaskStop") return null;
  if (/__(merge_pull_request|\w*auto_merge)$/.test(tool)) {
    return input.enabled === false || /__disable_/.test(tool) ? null : ask("合併 PR 由使用者決定");
  }
  if (tool.endsWith("__pull_request_review_write")) {
    return input.event === "APPROVE" ? ask("核准 PR 由使用者或自動核准流程決定") : null;
  }
  if (/__(push_files|create_or_update_file|delete_file)$/.test(tool)) {
    const safe = input.branch && !MAIN_BRANCHES.includes(input.branch);
    return safe ? null : deny("不可直接修改主分支,請改到工作分支並開 PR");
  }

  // Bash、PowerShell 與終端機用 command;context-mode 外掛用 code 或 commands
  const texts = input.commands ?? [input.command ?? input.code];
  if (!Array.isArray(texts) || !texts.length || texts.some((t) => typeof t !== "string")) {
    throw new Error("看不懂的工具輸入");
  }
  const language = String(input.language ?? "").toLowerCase();
  const terminal = tool.endsWith("__run_in_terminal");
  const isPowerShell = tool === "PowerShell" || POWERSHELLS.includes(language) || (terminal && process.platform === "win32");
  const isCode = language && !isPowerShell && !["shell", ...SHELLS].includes(language);
  // 沿用既有分頁時,不知道它目前在哪個資料夾
  const start = terminal ? (input.tab_id ? null : (input.cwd ?? cwd)) : cwd;

  // guessed:指令的實際內容或位置有一部分是推測的。只用來收回放行,不影響擋下與詢問
  const guessed = texts.some((text) => GIT_REDIRECT.test(text));
  const context = { cwd: start, previousCwd: null, stack: [], repos: {}, vars: {}, guessed };
  const verdicts = texts
    .flatMap((text) => (isCode ? commandsInCode(text) : [text]))
    .flatMap((text) => inspect(text, isPowerShell ? "powershell" : "bash", context));
  return verdicts.find((v) => v.decision === "deny") ?? verdicts[0] ?? null;
}

// 要問使用者之前,先確定看得懂在問什麼:指令要在 description 用中文寫用意,沒寫就退回去重寫。
// 合併 PR 之類的工具沒有指令,原因本身就說明了用意。
export function withPurpose(verdict, { tool_input: input = {} }) {
  if (verdict?.decision !== "ask" || !(input.command ?? input.code ?? input.commands)) return verdict;
  const purpose = String(input.description ?? "").trim().replace(/。$/, "");
  if ((purpose.match(/\p{Script=Han}/gu) ?? []).length < 5) {
    return deny(
      `這個動作要先問使用者:${verdict.reason}。請在 description 用一句繁體中文寫清楚要做什麼、為什麼、會不會改到東西,再執行一次;沒有這個欄位的工具,改用 Bash 或 PowerShell`,
    );
  }
  return ask(`用意:${purpose}。要先問你,因為${verdict.reason}`);
}

// 其他語言:只看傳給執行函式的字串,例如 os.system("git push")、run(["git", "push"]),當成 shell 指令檢查。
// 一般字串不看,否則寫一份提到 git push 的文件也會被擋。
// 也看先存進變數、後面再執行的寫法:cmd = ["git", "push"]; run(cmd)
const RUNS_VARIABLE = /\b(?:exec\w*|spawn\w*|system|popen|run|call|check_\w+)\s*\(\s*[A-Za-z_]\w*\s*[,)]/i;
const RUNS_COMMAND = /(?:\b(?:exec\w*|spawn\w*|system|popen|run|call|check_\w+|sh|shell|cmd)\s*\(\s*(?:\w+\s*=\s*)?\[?\s*|\$)$/i;

function commandsInCode(code) {
  const groups = [];
  const viaVariable = RUNS_VARIABLE.test(code);
  let end = 0;
  for (const match of code.matchAll(/(["'`])((?:\\[\s\S]|(?!\1)[\s\S])*)\1/g)) {
    const adjacent = groups.length && /^\s*,[\s[(]*$/.test(code.slice(end, match.index));
    if (adjacent) groups.at(-1).text += ` ${match[2]}`;
    else {
      const before = code.slice(Math.max(0, match.index - 80), match.index);
      groups.push({ text: match[2], runs: RUNS_COMMAND.test(before) || (viaVariable && /=\s*\[?\s*$/.test(before)) });
    }
    end = match.index + match[0].length;
  }
  return groups.filter((group) => group.runs).map((group) => group.text);
}

// context 記住執行到這裡時的資料夾與各專案的分支,才看得懂「cd 別處 && git push」。
function inspect(text, shell, context, depth = 0) {
  if (depth > 5) return [ask("指令巢狀太多層,無法判斷")];
  const verdicts = [];
  const saved = [];
  let before = null;
  for (const command of parse(text, shell)) {
    if (command === OPEN) saved.push({ ...context });
    else if (command === CLOSE) Object.assign(context, saved.pop());
    else {
      verdicts.push(...inspectCommand(command, before?.piped ? before : null, context, depth));
      before = command;
    }
  }
  return verdicts;
}

function inspectCommand({ words: all, stdin, guessed: outer }, before, context, depth) {
  if (depth > 5) return [ask("指令巢狀太多層,無法判斷")];
  const guessed = outer ?? context.guessed;
  const unsure = guessed || all.some((word) => /[$`]/.test(word));
  rememberVariable(all, context);
  const words = withoutPrefix(all.map((word) => expand(word, context)));
  if (!words.length) return [];

  const name = toolName(words[0]);
  const rest = words.slice(1);
  const again = (next) => inspectCommand({ words: next, stdin, guessed: unsure }, before, context, depth + 1);
  const script = (code, shell) => inspect(code, shell, { ...context, guessed: unsure }, depth + 1);

  if (name === "git") return inspectGit(rest, context, script, unsure);
  if (name === "gh") {
    // 切到某個 PR 的分支;名稱不重要,只要知道已經不在主分支
    if (rest[0] === "pr" && rest[1] === "checkout") setBranch(context, context.cwd, `pr-${rest[2]}`);
    return inspectGh(rest, guessed ? [] : all.slice(-rest.length));
  }
  if (isDynamic(words[0]) && ["push", "merge", "reset", "clean"].includes(rest[0])) return inspectGit(rest, context, script, true);
  if (changeDirectory(name, rest, context)) return [];
  if (START_PROCESS.includes(name)) {
    const flat = startProcessWords(rest);
    const at = flat.findIndex((w) => TOOLS.includes(toolName(w)));
    return at === -1 ? [] : again(flat.slice(at));
  }
  if (WRAPPERS.includes(name)) {
    const at = rest.findIndex((w) => TOOLS.includes(toolName(w)));
    if (at === -1) return [];
    return again(name === "xargs" ? [...rest.slice(at), "$(stdin)"] : rest.slice(at));
  }
  if (SHELLS.includes(name)) {
    const code = bashScript(rest);
    return code === null ? [] : script(code || stdin || pipedText(before), "bash");
  }
  if (POWERSHELLS.includes(name)) return inspectPowerShell(rest, script);
  if (name === "cmd") {
    const at = rest.findIndex((w) => /^\/{1,2}[ck]$/i.test(w));
    return at === -1 ? [] : script(rest.slice(at + 1).join(" ").replace(/\bcd\s+\/d\s+/gi, "cd "), "powershell");
  }
  if (INTERPRETERS.includes(name)) {
    const at = rest.findIndex((w) => /^(-c|-e|-p|-r|--eval|--print)$/.test(w));
    const code = at === -1 ? (rest.some((w) => !w.startsWith("-")) ? "" : stdin) : (rest[at + 1] ?? "");
    return commandsInCode(code).flatMap((line) => script(line, "bash"));
  }
  if (HTTP_CLIENTS.includes(name)) return inspectHttp(rest);
  if (EVALS.includes(name)) return script(rest.join(" ") || pipedText(before), name === "eval" ? "bash" : "powershell");
  return [];
}

// 記住 BRANCH=main、BRANCH=$(git branch --show-current) 與 PowerShell 的 $branch = ... ,之後才看得懂 $BRANCH
function rememberVariable(words, context) {
  const line = words.join(" ");
  const match = /^(?:\[[\w.]+\])?\$(\w+)\s*=\s*(.+)$/s.exec(line) ?? (words.length === 1 && /^([A-Za-z_]\w*)=(.*)$/s.exec(line));
  if (!match) return;
  const [, name, value] = match;
  const asks = new RegExp(`^${CURRENT_BRANCH}$`).test(value) ? `$(${value})` : value;
  context.vars = { ...context.vars, [name]: expand(asks, context) };
}

const expand = (word, { vars }) =>
  word.replace(/\$(?:\{(\w+)\}|(\w+))/g, (all, braced, plain) => {
    const name = braced ?? plain;
    const value = Object.hasOwn(vars, name) ? vars[name] : undefined;
    return value === undefined || /\s/.test(value.replace(ASKS_CURRENT, "")) ? all : value;
  });

// 去掉指令前面的 if、then、VAR=值,以及 PowerShell 的 $x =
function withoutPrefix(words) {
  let i = 0;
  while (i < words.length && (KEYWORDS.includes(words[i]) || /^[A-Za-z_]\w*\+?=/.test(words[i]))) i++;
  const [first = "", second] = words.slice(i);
  const variable = /^(?:\[[\w.]+\])?\$[\w:]+(\+?=(.*))?$/s.exec(first);
  if (!variable) return words.slice(i);
  if (variable[2]) return [variable[2], ...words.slice(i + 1)];
  if (variable[1]) return words.slice(i + 1);
  return /^\+?=$/.test(second) ? words.slice(i + 2) : words.slice(i);
}

// Start-Process 自己的選項(-WindowStyle Hidden 等)不是 git 的參數,要先去掉
function startProcessWords(args) {
  const words = [];
  for (let i = 0; i < args.length; i++) {
    if (/^-(FilePath|Arg\w*)$/i.test(args[i])) {
      do words.push(args[++i] ?? "");
      while (args[i]?.endsWith(",")); // 'a', 'b' 逗號後有空格時是同一個清單
    }
    else if (/^-(Wait|NoNewWindow|PassThru|UseNewEnvironment|LoadUserProfile)$/i.test(args[i])) continue;
    else if (/^-[A-Z][a-z]/.test(args[i])) i++;
    else words.push(args[i]);
  }
  return words.flatMap((w) => w.split(/[\s,@()'"]+/)).filter(Boolean);
}

// bash 的 -c 內容;"" 代表從標準輸入讀,null 代表執行腳本檔(看不到內容)
function bashScript(args) {
  for (let i = 0; i < args.length; i++) {
    if (!/^[-+]/.test(args[i])) return null;
    if (/^-[a-z]*c[a-z]*$/i.test(args[i])) return args[i + 1] ?? "";
    if (/^[-+][a-z]*o$/i.test(args[i])) i++; // -o pipefail
  }
  return "";
}

function inspectPowerShell(args, script) {
  for (let i = 0; i < args.length; i++) {
    const word = args[i];
    if (/^-e(c|n[a-z]*)?$/i.test(word)) return [ask("編碼過的 PowerShell 指令無法檢查內容")];
    if (/^-c(o(m[a-z]*)?)?$/i.test(word)) return script(args.slice(i + 1).join(" "), "powershell");
    if (/^-(ex[a-z]*|ep|w[a-z]*|v[a-z]*|inp[a-z]*|o[a-z]*|config[a-z]*|psc[a-z]*)$/i.test(word)) i++; // 帶值的選項
    else if (!word.startsWith("-")) return script(args.slice(i).join(" "), "powershell");
  }
  return [];
}

function pipedText(before) {
  if (!before) return "";
  const [first, ...rest] = before.words;
  if (PRINTERS.includes(toolName(first))) return rest.filter((w) => !/^-[neE]+$/.test(w)).join(" ");
  if (toolName(first) === "cat") return before.stdin;
  return rest.length ? "" : first; // PowerShell 的 "指令" | iex
}

// ---------------------------------------------------------------------------
// 資料夾與分支
// ---------------------------------------------------------------------------

function changeDirectory(name, args, context) {
  const go = (cwd) => {
    context.previousCwd = context.cwd;
    context.cwd = cwd;
    return true;
  };
  const target = args.find((w) => w === "-" || !w.startsWith("-"));
  if (["popd", "pop-location"].includes(name)) {
    const back = context.stack.at(-1) ?? null;
    context.stack = context.stack.slice(0, -1);
    return go(back);
  }
  if (["pushd", "push-location"].includes(name)) context.stack = [...context.stack, context.cwd];
  else if (!["cd", "chdir", "set-location", "sl"].includes(name)) return false;
  if (target === undefined) return go(name === "cd" ? homedir() : context.cwd);
  return go(target === "-" ? context.previousCwd : moveTo(context.cwd, target));
}

// 回傳 null 代表無法得知實際位置
function moveTo(cwd, target) {
  if (isDynamic(target)) return null;
  let path = target.replaceAll("\\", "/").replace(/^~(?=$|\/)/, homedir()); // PowerShell 在 Linux 也接受反斜線
  if (process.platform === "win32" && path.startsWith("/")) {
    // Git Bash 的路徑:/d/... 是磁碟機,/tmp 是系統暫存資料夾,其他的無法得知
    if (/^\/[a-z](\/|$)/i.test(path)) path = path.replace(/^\/([a-z])/i, "$1:/");
    else if (/^\/tmp(\/|$)/.test(path)) path = tmpdir() + path.slice(4);
    else return null;
  }
  if (isAbsolute(path)) return resolve(path);
  return cwd === null ? null : resolve(cwd, path);
}

function runGit(cwd, args) {
  if (cwd === null) return "";
  try {
    return execFileSync("git", args, {
      cwd,
      encoding: "utf8",
      stdio: ["ignore", "pipe", "ignore"],
      timeout: 3000,
      windowsHide: true,
    }).trim();
  } catch {
    return ""; // 資料夾還不存在、不是 Git 專案,或查不到
  }
}

// 同一個專案的不同子資料夾共用分支,所以用專案根目錄當索引
function repoOf(cwd) {
  if (cwd === null) return "?";
  return resolve(runGit(cwd, ["rev-parse", "--show-toplevel"]) || cwd);
}

function setBranch(context, cwd, current) {
  const { current: previous } = branchesOf({ cwd, repos: context.repos });
  context.repos = { ...context.repos, [repoOf(cwd)]: { current, previous } };
}

// 目前與前一個分支;null 代表不知道。指令裡切換過就用切換後的結果。
function branchesOf({ cwd, repos }) {
  return (
    repos[repoOf(cwd)] ?? {
      current: runGit(cwd, ["symbolic-ref", "--short", "-q", "HEAD"]) || null,
      previous: runGit(cwd, ["rev-parse", "--abbrev-ref", "@{-1}"]) || null,
    }
  );
}

function isMain(branch, { cwd }) {
  if (MAIN_BRANCHES.includes(branch.toLowerCase())) return true;
  return runGit(cwd, ["symbolic-ref", "--short", "-q", "refs/remotes/origin/HEAD"]) === `origin/${branch}`;
}

// ---------------------------------------------------------------------------
// git
// ---------------------------------------------------------------------------

function inspectGit(args, context, script, unsure) {
  const here = { cwd: context.cwd, repos: context.repos };
  let i = 0;
  for (; i < args.length && args[i].startsWith("-"); i++) {
    const option = args[i];
    if (option === "-C") here.cwd = moveTo(here.cwd, args[++i] ?? "");
    else if (option.startsWith("--git-dir")) {
      here.cwd = null;
      if (option === "--git-dir") i++;
    } else if (["-c", "--work-tree", "--namespace", "--config-env"].includes(option)) {
      if (option === "-c" && /^alias\./i.test(args[i + 1] ?? "")) return [ask("臨時別名無法判斷實際執行的 git 指令")];
      i++;
    }
  }
  const sub = args[i];
  const rest = args.slice(i + 1);
  here.exact = !unsure && i === 2 && args[0] === "-C" && isFullPath(args[1]) ? args[1] : null;
  if (sub === undefined) return [];
  if (isDynamic(sub)) return [ask("git 子指令是變數,無法判斷")];

  const short = (letter) => rest.some((w) => /^-[a-zA-Z]+$/.test(w) && w.includes(letter));
  const long = (...names) => rest.some((w) => names.some((n) => w === n || w.startsWith(`${n}=`)));
  const plain = rest.filter((w) => w === "-" || !w.startsWith("-"));
  const remember = (current) => setBranch(context, here.cwd, current);

  switch (sub) {
    case "push":
      return inspectPush(rest, here);
    case "checkout":
    case "switch":
      return inspectSwitch(sub, rest, here, remember);
    case "restore": {
      const indexOnly = (short("S") || long("--staged")) && !(short("W") || long("--worktree"));
      return !indexOnly && plain.some((p) => isWide(p, here)) ? discard("會捨棄整個資料夾尚未提交的修改", here) : [];
    }
    case "reset":
      return long("--hard") ? discard("reset --hard 會捨棄尚未提交的修改", here) : [];
    case "clean":
      if (short("n") || long("--dry-run")) return [];
      return short("f") || long("--force") ? discard("git clean 會永久刪除未追蹤的檔案", here) : [];
    case "branch":
      if (short("m") || short("M") || long("--move")) {
        if (plain.length === 1) remember(plain[0]);
        return [];
      }
      return short("D") || short("f") || long("--force") ? discard("會強制刪除或移動分支", here) : [];
    case "stash":
      return ["drop", "clear"].includes(rest[0]) ? discard("會永久刪除暫存的修改", here) : [];
    case "merge":
      if (long("--abort", "--quit", "--continue")) return [];
      return inspectMerge(plain, here);
    case "pull":
      return plain.length > 1 ? inspectMerge(plain.slice(1).map((b) => `origin/${b}`), here) : [];
    case "subtree": {
      const [action, ...names] = rest.filter((w, k) => !w.startsWith("-") && !["-P", "--prefix"].includes(rest[k - 1]));
      return action === "push" ? inspectPush(["subtree", names.at(-1) ?? ""], here) : [];
    }
    case "submodule":
      return rest[0] === "foreach" ? script(rest.slice(1).filter((w) => !w.startsWith("--")).join(" "), "bash") : [];
    case "filter-branch":
    case "filter-repo":
      return [ask("會改寫整個提交歷史")];
    default:
      return [];
  }
}

// 會捨棄修改的動作要問。系統暫存資料夾裡的獨立副本是測試用的,捨棄也不影響使用者的專案,所以不問。
// 只有寫成「git -C 完整路徑 子指令」(here.exact)才放行:cd 在背景、管線或別種 shell 裡不一定有效,
// 照推測的位置放行,可能會捨棄使用者專案的修改。推測在暫存資料夾或不知道在哪時,請 Claude 寫清楚,不拿去問人。
function discard(reason, { cwd, exact }) {
  if (exact) {
    if (isTempCopy(exact)) return [];
    if (!inTemp(exact) || existsSync(exact)) return [ask(reason)];
    return [deny("這個資料夾還不存在,無法確定是不是獨立副本。請先用一個指令建立副本,再用另一個指令捨棄裡面的修改")];
  }
  if (cwd !== null && !inTemp(cwd)) return [ask(reason)];
  return [deny("無法確定會捨棄哪個資料夾的修改。請寫成 git -C <完整路徑> <子指令>,路徑直接寫出來,不用變數、cd 或 GIT_DIR(Windows 用 C:/ 開頭),再執行一次")];
}

const isFullPath = (path) => (process.platform === "win32" ? /^([a-z]:[\\/]|[\\/]{2})/i : /^\//).test(path);

// 工作資料夾與 .git 都要在暫存資料夾裡。git worktree 開出來的資料夾和原本的專案共用分支與暫存,不算獨立副本。
function isTempCopy(path) {
  const places = runGit(path, ["rev-parse", "--path-format=absolute", "--show-toplevel", "--git-common-dir"]).split("\n");
  return places.length === 2 && places.every(inTemp);
}

const inTemp = (path) => realPath(path).startsWith(realPath(tmpdir()) + sep);

// 換成實際路徑再比,才不會被連結或 Windows 的短檔名影響
function realPath(path) {
  try {
    return realpathSync.native(path);
  } catch {
    return resolve(path); // 還不存在
  }
}

// 會影響整批檔案的路徑。單一檔案不問:那通常是 Claude 還原自己剛才的修改。
function isWide(path, { cwd }) {
  if ([".", "./", ":/"].includes(path) || /[*?]/.test(path) || path.endsWith("/")) return true;
  const full = cwd === null ? null : moveTo(cwd, path);
  return full !== null && existsSync(full) && statSync(full).isDirectory();
}

function inspectSwitch(sub, args, here, remember) {
  const create = args.findIndex((w) => /^-[bBcC]$/.test(w) || ["--create", "--force-create", "--orphan"].includes(w));
  if (create !== -1) {
    remember(args[create + 1] ?? null);
    return [];
  }
  const split = args.indexOf("--");
  const names = (split === -1 ? args : args.slice(0, split)).filter((w) => w === "-" || !w.startsWith("-"));
  let paths = split === -1 ? [] : args.slice(split + 1);
  if (sub === "checkout" && split === -1) {
    // git checkout main 檔案、git checkout 檔案:還原檔案,不是切換分支
    if (names.length > 1) paths = names.slice(1);
    else if (names.length && isFile(names[0], here)) paths = names;
  }
  if (paths.length) return paths.some((p) => isWide(p, here)) ? discard("會捨棄整個資料夾尚未提交的修改", here) : [];

  if (names.length) {
    const [name] = names;
    const track = args.some((w) => w === "-t" || w.startsWith("--track"));
    if (name === "-" || name === "@{-1}") remember(branchesOf(here).previous);
    else if (isDynamic(name)) remember(null);
    else remember(track ? name.replace(/^[^/]+\//, "") : name);
  }
  const force = args.some((w) => ["--force", "--discard-changes"].includes(w) || /^-[a-zA-Z]*f/.test(w));
  return force ? discard("會捨棄尚未提交的修改", here) : [];
}

function isFile(name, here) {
  if (isWide(name, here)) return true;
  if (here.cwd === null || !existsSync(resolve(here.cwd, name))) return false;
  // 檔案與分支同名時,git 會當成分支
  return !["heads", "remotes/origin"].some((kind) => runGit(here.cwd, ["rev-parse", "-q", "--verify", `refs/${kind}/${name}`]));
}

function inspectMerge(sources, here) {
  const { current } = branchesOf(here);
  if (current === null) return [ask("無法判斷目前分支,可能會合併到主分支")];
  // 只是跟上遠端的同一個分支,不算合併別人的修改
  const own = ["@{u}", "@{upstream}", "FETCH_HEAD", `origin/${current}`];
  if (!isMain(current, here) || sources.every((s) => own.includes(s))) return [];
  return [ask("合併到主分支由使用者決定")];
}

function inspectPush(args, here) {
  const refs = [];
  let all = false;
  let tagsOnly = false;
  for (let i = 0; i < args.length; i++) {
    const arg = args[i];
    if (arg === "--") {
      refs.push(...args.slice(i + 1));
      break;
    }
    if (arg.startsWith("--no-")) continue;
    if (arg.startsWith("--")) {
      // git 接受縮寫,例如 --forc、--del
      if (arg === "--dry-run") return [];
      if (arg.startsWith("--forc")) return [deny("不可強制推送")];
      if (/^--(mi|pru)/.test(arg)) return [deny("這個選項會刪除遠端分支")];
      if (arg.startsWith("--de")) return [deny("不可刪除遠端分支")];
      if (/^--(al|br)/.test(arg)) all = true;
      if (arg === "--tags") tagsOnly = true;
      if (["--push-option", "--receive-pack", "--exec", "--repo"].includes(arg)) i++;
    } else if (/^-[vqnfud46]*(o.*)?$/.test(arg) && arg !== "-") {
      const flags = arg.slice(1);
      const letters = flags.includes("o") ? flags.slice(0, flags.indexOf("o")) : flags;
      if (letters.includes("n")) return [];
      if (letters.includes("f")) return [deny("不可強制推送")];
      if (letters.includes("d")) return [deny("不可刪除遠端分支")];
      if (flags.endsWith("o")) i++;
    } else {
      refs.push(arg);
    }
  }
  if (all) return [deny("會連主分支一起推送,請只推工作分支")];

  const targets = refs.slice(1); // 第一個是遠端名稱
  if (!targets.length) return tagsOnly ? [] : checkTarget(defaultPushTarget(here), here);
  return targets.flatMap((ref) => {
    if (ref.startsWith("+")) return [deny("不可強制推送")];
    if (ref === ":") return [deny("會連主分支一起推送,請只推工作分支")];
    if (ref.startsWith(":")) return [deny("不可刪除遠端分支")];
    // 先把變數與巢狀指令換成 $,裡面的冒號才不會被當成「來源:目標」
    const flat = ref.replace(ASKS_CURRENT, "HEAD").replace(/\$\{[^}]*\}|\$?\([\s\S]*\)|`[\s\S]*`/g, "$$");
    const target = flat.slice(flat.lastIndexOf(":") + 1).replace(/^(refs\/)?heads\//, "");
    if (["HEAD", "@"].includes(target)) return checkTarget(branchesOf(here).current, here);
    if (isDynamic(target)) return [ask("推送目標要執行後才知道,無法判斷是不是主分支")];
    return checkTarget(target, here);
  });
}

// 沒寫分支的 git push 會推到哪裡:優先看 git 自己的設定,查不到就是目前分支。
function defaultPushTarget(here) {
  const { current } = branchesOf(here);
  if (current === null) return null;
  const upstream = runGit(here.cwd, ["rev-parse", "--symbolic-full-name", `${current}@{push}`]);
  return /^refs\/remotes\/[^/]+\/(.+)$/.exec(upstream)?.[1] ?? current;
}

function checkTarget(target, here) {
  if (target === null) return [ask("無法判斷會推到哪個分支,請寫明目標,例如 git push -u origin 分支名稱")];
  return isMain(target, here) ? [deny(`不可直接推送到 ${target},請推到工作分支並開 PR`)] : [];
}

// ---------------------------------------------------------------------------
// gh
// ---------------------------------------------------------------------------

const GH_ASK = {
  "pr merge": "合併 PR 由使用者決定",
  "repo create": "會在 GitHub 建立新的 repo",
  "repo edit": "會改變 repo 設定或公開狀態",
  "repo rename": "會改變 repo 名稱",
  "repo archive": "會封存 repo",
  "release create": "會對外發布版本",
  "release edit": "會改變已發布的版本",
  "release upload": "會改變已發布的版本",
  "release delete": "會刪除已發布的版本",
  "gist create": "會把內容發布到 GitHub Gist",
  "workflow run": "會觸發部署或自動化流程",
  "secret set": "會改變憑證",
  "secret delete": "會刪除憑證",
  "secret remove": "會刪除憑證",
  "auth token": "會顯示登入權杖",
  "ssh-key add": "會新增帳號金鑰",
  "gpg-key add": "會新增帳號金鑰",
};

// written 是展開變數之前的文字,和 args 一一對應;空的代表只能推測。
// 迴圈裡的 $w 之類的變數可能推測錯,所以要 verify 這個名稱真的寫在指令裡才放行。
const VERIFY_UNCLEAR = "看起來只是觸發驗證,但無法確定。請把 verify.yml 直接寫在指令裡,不用變數;用 gh workflow run 時緊接在 run 後面。再執行一次";

function inspectGh(args, written) {
  const plain = [];
  for (let i = 0; i < args.length; i++) {
    if (["-R", "--repo", "--hostname"].includes(args[i])) i++;
    else if (!args[i].startsWith("-")) plain.push(args[i]);
  }
  const key = plain.slice(0, 2).join(" ");
  const has = (...names) => args.some((w) => names.some((n) => w === n || w.startsWith(`${n}=`)));
  if (key === "repo delete") return [deny("不可刪除 repo")];
  if (key === "pr close" && has("-d", "--delete-branch")) return [deny("不可刪除遠端分支")];
  if (key === "pr review" && (has("--approve") || args.some((w) => /^-[bcr]*a/.test(w)))) return [ask("核准 PR 由使用者或自動核准流程決定")];
  if (key === "workflow run") {
    const at = args.indexOf("run") + 1;
    const workflow = args[at] ?? "";
    if (VERIFY.test(workflow)) return VERIFY.test(written[at]) ? [] : [deny(VERIFY_UNCLEAR)];
    if (workflow.startsWith("-") && args.some((w) => VERIFY.test(w))) return [deny(VERIFY_UNCLEAR)];
  }
  if (GH_ASK[key]) return [ask(GH_ASK[key])];
  const at = args.indexOf("api") + 1;
  return plain[0] === "api" ? inspectGhApi(args.slice(at), written.slice(at)) : [];
}

function inspectGhApi(args, written) {
  let path;
  let endpoint;
  let method = "";
  let hasBody = false;
  for (let i = 0; i < args.length; i++) {
    const [name, value] = args[i].split(/=(.*)/s);
    if (["-X", "--method"].includes(name)) method = value ?? args[++i] ?? "";
    else if (/^-X./.test(args[i])) method = args[i].slice(2);
    else if (/^(-[fF]|--field|--raw-field|--input)$/.test(name) || /^-[fF]./.test(args[i])) {
      hasBody = true;
      if (value === undefined && !/^-[fF]./.test(args[i])) i++;
    } else if (/^(-[Hqtp]|--header|--jq|--template|--preview|--hostname|--cache)$/.test(name)) i += value === undefined ? 1 : 0;
    else if (!args[i].startsWith("-")) {
      endpoint ??= i;
      path ??= args[i].replace(/^\//, "").replace(/\?.*$/, "");
    }
  }
  const verb = method || (hasBody ? "POST" : "GET"); // 有附資料時 gh 會自動用 POST
  if (verb.toUpperCase() === "POST" && VERIFY_API.test(args[endpoint])) return VERIFY_API.test(written[endpoint]) ? [] : [deny(VERIFY_UNCLEAR)];
  return judgeApi(path ?? "", verb, args.join(" "));
}

// 用 curl 或 Invoke-RestMethod 直接呼叫 GitHub API
function inspectHttp(args) {
  const url = args.map((w) => /^https:\/\/api\.github\.com\/([^?]*)/i.exec(w)).find(Boolean);
  if (!url) return [];
  const at = args.findIndex((w) => /^(-X|--request|--method|-Method)$/i.test(w));
  const attached = args.map((w) => /^(?:-X|--(?:request|method)=)(\w+)$/.exec(w)?.[1]).find(Boolean);
  const hasBody = !args.some((w) => ["-G", "--get"].includes(w)) && args.some((w) => /^(-d|--data\S*|--json|-F|--form|-Body|--post-data\S*)$/i.test(w));
  return judgeApi(url[1], (at === -1 ? attached : args[at + 1]) ?? (hasBody ? "POST" : "GET"), args.join(" "));
}

function judgeApi(path, verb, everything) {
  const method = verb.toUpperCase();
  if (path === "graphql") {
    if (!/\bmutation\b/.test(everything)) return [];
    const routine = /\b(un)?resolveReviewThread\b|\baddPullRequestReviewThreadReply\b|\baddComment\b/.test(everything);
    const risky = /merge|delete|remove|approve|ref\b|branch|commit|repository\b|protection/i.test(everything);
    return routine && !risky ? [] : [ask("會透過 GitHub API 修改資料")];
  }
  if (["GET", "HEAD"].includes(method)) return [];
  if (/\/merges?$/.test(path)) return [ask("合併 PR 由使用者決定")];
  // 開 PR、開議題、留言、加標籤都是日常工作
  const routine =
    (method === "POST" && /\/(pulls|issues)$/.test(path)) ||
    (method === "PATCH" && /\/(pulls|issues)\/\d+$/.test(path)) ||
    (method !== "DELETE" && /\/(comments|replies|reactions|labels|assignees|requested_reviewers)(\/\d+)?$/.test(path));
  return routine ? [] : [ask(`會透過 GitHub API 修改資料(${method} ${path})`)];
}
