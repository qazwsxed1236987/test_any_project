// 危險指令把關。
//
// Claude 每次執行 shell 指令前,Claude Code 會先把指令從標準輸入傳進來。這裡只看 git 與 gh:
//   deny  直接擋下(強制推送、推到主分支、刪除遠端分支…)
//   ask   跳出詢問,由使用者決定(合併 PR、捨棄未提交的修改…)
//   其他  不表示意見,照原本的權限流程走
//
// 這是護欄,不是安全邊界:寫在腳本檔裡的 git 指令看不到,最後一關仍要靠 GitHub 分支保護。
import { execFileSync } from "node:child_process";
import { readFileSync } from "node:fs";
import { homedir } from "node:os";
import { isAbsolute, resolve } from "node:path";
import { pathToFileURL } from "node:url";

const MAIN_BRANCHES = ["main", "master"];
const SHELLS = ["bash", "sh", "zsh", "dash", "ksh"];
const POWERSHELLS = ["powershell", "pwsh"];
const EVALS = ["eval", "iex", "invoke-expression"];
const START_PROCESS = ["start-process", "saps", "start"];
const WRAPPERS = ["sudo", "doas", "env", "command", "exec", "nohup", "nice", "timeout", "time", "xargs", "stdbuf", "winpty", "builtin"];
const KEYWORDS = ["if", "then", "else", "elif", "do", "while", "until", "!", "{", "}"];
const CHANGE_DIR = ["cd", "chdir", "pushd", "set-location", "sl"];
const TOOLS = ["git", "gh", "cmd", ...SHELLS, ...POWERSHELLS, ...EVALS];

const deny = (reason) => ({ decision: "deny", reason });
const ask = (reason) => ({ decision: "ask", reason });

// ---------------------------------------------------------------------------
// 第一步:把一段 shell 文字拆成一個個指令。
// 引號、註解、重新導向與 heredoc 都要認得,否則 commit 訊息裡提到 git push 也會被誤判。
// ---------------------------------------------------------------------------

const OPEN = { scope: "open" }; // 子 shell 開始:裡面切換資料夾不影響外面
const CLOSE = { scope: "close" };

export function parse(text, shell = "bash") {
  const commands = [];
  scan(text, 0, shell === "powershell", "", commands);
  return commands;
}

// scan 從 start 讀到 end 字元(或文字結尾),把找到的指令放進 commands,回傳讀到的位置。
function scan(text, start, ps, end, commands) {
  let i = start;
  let word = null; // null 代表目前不在任何字裡面,和空字串 "" 不同
  let next = ""; // 下一個字的用途:"drop" 是重新導向的目標,"stdin" 是 here-string
  let command = { words: [], stdin: "" };
  let heredocs = [];

  const add = (s) => {
    word = (word ?? "") + s;
  };
  const endWord = () => {
    if (word === null) return;
    if (next === "stdin") command.stdin += `${word}\n`;
    else if (next !== "drop") command.words.push(word);
    word = null;
    next = "";
  };
  const endCommand = () => {
    endWord();
    next = "";
    if (command.words.length) commands.push(command);
    command = { words: [], stdin: "" };
  };
  const nested = (from, close) => {
    commands.push(OPEN);
    const stop = scan(text, from, ps, close, commands);
    commands.push(CLOSE);
    return stop;
  };
  // 巢狀指令的原文留在字裡,之後才看得出「這個值要執行後才知道」。
  const substitute = (from, close) => {
    const stop = nested(from, close);
    add(text.slice(i, stop));
    i = stop;
  };

  while (i < text.length) {
    const c = text[i];
    const peek = text[i + 1];

    if (end && c === end) {
      endCommand();
      return i + 1;
    }
    if (c === "\n") {
      endCommand();
      i++;
      for (const heredoc of heredocs) i = readHeredoc(text, i, heredoc, commands);
      heredocs = [];
    } else if (c === " " || c === "\t" || c === "\r") {
      endWord();
      i++;
    } else if (c === "#" && word === null) {
      while (i < text.length && text[i] !== "\n") i++;
    } else if (ps && c === "@" && (peek === "'" || peek === '"') && word === null) {
      i = readHereString(text, i, peek, add, commands);
    } else if (c === "'" || (!ps && c === "$" && peek === "'")) {
      const escapes = c === "$"; // $'...' 裡的反斜線有作用,一般單引號沒有
      i += escapes ? 2 : 1;
      add("");
      while (i < text.length) {
        if (text[i] === "'" && ps && text[i + 1] === "'") i++;
        else if (text[i] === "'") break;
        else if (escapes && text[i] === "\\") i++;
        add(text[i++] ?? "");
      }
      i++;
    } else if (c === '"') {
      i++;
      add("");
      while (i < text.length && !(text[i] === '"' && !(ps && text[i + 1] === '"'))) {
        const d = text[i];
        const e = text[i + 1];
        if (d === "$" && e === "(") substitute(i + 2, ")");
        else if (!ps && d === "`") substitute(i + 1, "`");
        else if (ps ? d === "`" || d === '"' : d === "\\" && /["\\$`\n]/.test(e ?? "")) {
          add(e ?? "");
          i += 2;
        } else {
          add(d);
          i++;
        }
      }
      i++;
    } else if (c === "$" && peek === "(") {
      substitute(i + 2, ")");
    } else if (c === "$" && peek === "{") {
      const close = text.indexOf("}", i);
      const stop = close === -1 ? text.length : close + 1;
      add(text.slice(i, stop));
      i = stop;
    } else if (c === "`" && !ps) {
      substitute(i + 1, "`");
    } else if (c === (ps ? "`" : "\\")) {
      // 跳脫字元;放在行尾代表下一行還是同一個指令
      const newline = /^\r?\n/.exec(text.slice(i + 1, i + 3));
      if (newline) i += 1 + newline[0].length;
      else {
        add(peek ?? "");
        i += 2;
      }
    } else if (c === ">" || c === "<" || (c === "&" && peek === ">")) {
      if (word !== null && /^(\d+|\*)$/.test(word)) word = null; // 2> 的 2 不是參數
      else endWord();
      const heredoc = c === "<" && !ps && /^<<(-?)[ \t]*(\\?)(['"]?)([^\s'"<>;&|()]+)\3/.exec(text.slice(i, i + 200));
      if (heredoc && text[i + 2] !== "<") {
        const [all, dash, escaped, quote, delimiter] = heredoc;
        heredocs.push({ command, delimiter, stripTabs: dash === "-", literal: Boolean(escaped || quote) });
        i += all.length;
      } else if (!ps && text.startsWith("<<<", i)) {
        next = "stdin";
        i += 3;
      } else {
        i++;
        while (/[<>|&]/.test(text[i] ?? "")) i++;
        if (text[i] === "(") i = nested(i + 1, ")");
        else next = "drop";
      }
    } else if (c === "&" || c === "|" || c === ";" || c === ")") {
      endCommand();
      i++;
    } else if (c === "(") {
      if (word !== null || command.words.length) substitute(i + 1, ")");
      else i = nested(i + 1, ")");
    } else if ((c === "{" || c === "}") && (ps || (word === null && /^(\s|;|$)/.test(peek ?? "")))) {
      endCommand();
      i++;
    } else {
      add(c);
      i++;
    }
  }
  endCommand();
  return i;
}

function readHeredoc(text, start, { command, delimiter, stripTabs, literal }, commands) {
  let i = start;
  let body = "";
  while (i < text.length) {
    let stop = text.indexOf("\n", i);
    if (stop === -1) stop = text.length;
    const line = text.slice(i, stop).replace(/\r$/, "");
    i = Math.min(stop + 1, text.length);
    if ((stripTabs ? line.replace(/^\t+/, "") : line) === delimiter) break;
    body += `${line}\n`;
  }
  command.stdin += body;
  if (!literal) scanSubstitutions(body, false, commands);
  return i;
}

function readHereString(text, start, quote, add, commands) {
  const open = text.indexOf("\n", start);
  const close = text.indexOf(`\n${quote}@`, start);
  if (open === -1 || close === -1) {
    add(text.slice(start, start + 2));
    return start + 2;
  }
  const body = text.slice(open + 1, Math.max(open + 1, close));
  add(body);
  if (quote === '"') scanSubstitutions(body, true, commands);
  return close + 3;
}

// 沒加引號的 heredoc 仍會執行裡面的 $( ) 與反引號。
function scanSubstitutions(body, ps, commands) {
  let i = 0;
  while (i < body.length) {
    const dollar = body[i] === "$" && body[i + 1] === "(";
    if (dollar || (!ps && body[i] === "`")) {
      commands.push(OPEN);
      i = scan(body, i + (dollar ? 2 : 1), ps, dollar ? ")" : "`", commands);
      commands.push(CLOSE);
    } else {
      i += body[i] === (ps ? "`" : "\\") ? 2 : 1;
    }
  }
}

// ---------------------------------------------------------------------------
// 第二步:逐一判斷指令。
// context 記住執行到這裡時的資料夾與分支,才看得懂「cd 別處 && git push」。
// ---------------------------------------------------------------------------

export function inspect(text, shell, context, depth = 0) {
  if (depth > 5) return [ask("指令巢狀太多層,無法判斷")];
  const verdicts = [];
  const saved = [];
  for (const command of parse(text, shell)) {
    if (command === OPEN) saved.push({ ...context });
    else if (command === CLOSE) Object.assign(context, saved.pop());
    else verdicts.push(...inspectCommand(command, context, depth));
  }
  return verdicts;
}

function inspectCommand({ words: all, stdin }, context, depth) {
  let words = all;
  while (words.length && (KEYWORDS.includes(words[0]) || /^[A-Za-z_]\w*\+?=/.test(words[0]))) words = words.slice(1);
  if (/^\$/.test(words[0] ?? "") && words[1] === "=") words = words.slice(2); // PowerShell 的 $x = ...
  if (!words.length) return [];

  const name = toolName(words[0]);
  const rest = words.slice(1);
  const again = (next) => inspectCommand({ words: next, stdin }, context, depth + 1);
  const script = (code, shell) => inspect(code, shell, { ...context }, depth + 1);
  if (depth > 5) return [ask("指令巢狀太多層,無法判斷")];

  if (name === "git") return inspectGit(rest, context);
  if (name === "gh") return inspectGh(rest);
  if (CHANGE_DIR.includes(name)) {
    const target = rest.find((w) => w === "-" || !w.startsWith("-"));
    context.cwd = target === undefined ? homedir() : moveTo(context.cwd, target);
    context.branch = null;
    return [];
  }
  if (START_PROCESS.includes(name)) {
    const parts = rest.filter((w) => !/^-(ArgumentList|Args|FilePath|NoNewWindow|Wait|PassThru)$/i.test(w));
    const flat = parts.flatMap((w) => w.split(/[\s,]+/)).filter(Boolean);
    const at = flat.findIndex((w) => TOOLS.includes(toolName(w)));
    return at === -1 ? [] : again(flat.slice(at));
  }
  if (WRAPPERS.includes(name)) {
    const at = rest.findIndex((w) => TOOLS.includes(toolName(w)));
    if (at === -1) return [];
    return again(name === "xargs" ? [...rest.slice(at), "$(stdin)"] : rest.slice(at));
  }
  if (SHELLS.includes(name)) {
    const at = rest.findIndex((w) => /^-[a-z]*c[a-z]*$/i.test(w));
    if (at !== -1) return script(rest[at + 1] ?? "", "bash");
    return stdin ? script(stdin, "bash") : [];
  }
  if (POWERSHELLS.includes(name)) {
    if (rest.some((w) => /^-e(c|n\w*)?$/i.test(w))) return [ask("編碼過的 PowerShell 指令無法檢查內容")];
    if (rest.some((w) => /^-f(i(le?)?)?$/i.test(w))) return [];
    const at = rest.findIndex((w) => /^-c(o\w*)?$/i.test(w));
    const code = at === -1 ? rest.filter((w) => !w.startsWith("-")) : rest.slice(at + 1);
    return script(code.join(" "), "powershell");
  }
  if (name === "cmd") {
    const at = rest.findIndex((w) => /^\/{1,2}[ck]$/i.test(w));
    return at === -1 ? [] : script(rest.slice(at + 1).join(" "), "powershell");
  }
  if (EVALS.includes(name)) return script(rest.join(" "), name === "eval" ? "bash" : "powershell");
  return [];
}

const toolName = (word) =>
  word
    .replaceAll("\\", "/")
    .split("/")
    .pop()
    .toLowerCase()
    .replace(/\.(exe|cmd|bat)$/, "");

// 這個值要執行後才知道(變數、萬用字元、巢狀指令)
const isDynamic = (word) => /[$`*?{]/.test(word);

function moveTo(cwd, target) {
  if (target === "-" || isDynamic(target)) return null;
  let path = target.replace(/^~(?=$|[\\/])/, homedir());
  if (process.platform === "win32") path = path.replace(/^\/([a-z])(?=$|\/)/i, "$1:/"); // Git Bash 的 /d/...
  if (isAbsolute(path)) return resolve(path);
  return cwd === null ? null : resolve(cwd, path);
}

function runGit(cwd, args) {
  try {
    return execFileSync("git", args, {
      cwd,
      encoding: "utf8",
      stdio: ["ignore", "pipe", "ignore"],
      timeout: 3000,
      windowsHide: true,
    }).trim();
  } catch {
    return ""; // 不是 Git 專案,或查不到
  }
}

// ---------------------------------------------------------------------------
// git 規則
// ---------------------------------------------------------------------------

function inspectGit(args, context) {
  const here = { ...context };
  let i = 0;
  for (; i < args.length && args[i].startsWith("-"); i++) {
    const option = args[i];
    if (option === "-C") {
      here.cwd = moveTo(here.cwd, args[++i] ?? "");
      here.branch = null;
    } else if (["-c", "--git-dir", "--work-tree", "--namespace", "--config-env"].includes(option)) {
      if (option === "-c" && /^alias\./i.test(args[i + 1] ?? "")) return [ask("臨時別名無法判斷實際執行的 git 指令")];
      if (option === "--git-dir") here.cwd = null;
      i++;
    } else if (option.startsWith("--git-dir=")) {
      here.cwd = null;
    }
  }
  const sub = args[i];
  const rest = args.slice(i + 1);
  if (sub === undefined) return [];
  if (isDynamic(sub)) return [ask("git 子指令是變數,無法判斷")];

  const short = (letter) => rest.some((w) => /^-[a-zA-Z]+$/.test(w) && w.includes(letter));
  const long = (...names) => rest.some((w) => names.some((n) => w === n || w.startsWith(`${n}=`)));
  const everything = rest.some((w) => [".", "./", ":/", "*"].includes(w));

  switch (sub) {
    case "push":
      return inspectPush(rest, here);
    case "checkout":
    case "switch": {
      // 記住切到哪個分支,後面接著 git push 時才判斷得對
      const create = rest.findIndex((w) => /^-[bBcC]$/.test(w) || w === "--create" || w === "--orphan");
      const target = create === -1 ? rest.find((w) => !w.startsWith("-")) : rest[create + 1];
      if (here.cwd === context.cwd && target && !rest.includes("--")) context.branch = target;
      const discard = short("f") || long("--force", "--discard-changes") || (sub === "checkout" && everything);
      return discard ? [ask("會捨棄尚未提交的修改")] : [];
    }
    case "reset":
      return long("--hard") ? [ask("reset --hard 會捨棄尚未提交的修改")] : [];
    case "clean":
      if (short("n") || long("--dry-run")) return [];
      return short("f") || long("--force") ? [ask("git clean 會永久刪除未追蹤的檔案")] : [];
    case "restore": {
      const indexOnly = (short("S") || long("--staged")) && !(short("W") || long("--worktree"));
      return everything && !indexOnly ? [ask("會捨棄尚未提交的修改")] : [];
    }
    case "branch":
      return short("D") || short("f") || long("--force") ? [ask("會強制刪除或移動分支")] : [];
    case "stash":
      return ["drop", "clear"].includes(rest[0]) ? [ask("會永久刪除暫存的修改")] : [];
    case "merge":
      if (long("--abort", "--quit", "--continue")) return [];
      return MAIN_BRANCHES.includes(currentBranch(here)) ? [ask("合併到主分支由使用者決定")] : [];
    case "filter-branch":
    case "filter-repo":
      return [ask("會改寫整個提交歷史")];
    default:
      return [];
  }
}

function currentBranch({ cwd, branch }) {
  if (branch) return branch;
  return cwd === null ? null : runGit(cwd, ["symbolic-ref", "--short", "-q", "HEAD"]);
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
    } else if (/^-./.test(arg)) {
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
    const target = ref.slice(ref.lastIndexOf(":") + 1);
    const asksCurrent = /^\$\(\s*git (branch --show-current|rev-parse --abbrev-ref HEAD|symbolic-ref --short HEAD)\s*\)$/;
    if (["HEAD", "@"].includes(target) || asksCurrent.test(target)) return checkTarget(currentBranch(here), here);
    if (isDynamic(target)) return [ask(`推送目標「${target}」要執行後才知道,無法判斷是不是主分支`)];
    return checkTarget(target, here);
  });
}

// 沒寫分支的 git push 會推到哪裡:優先看 git 自己的設定,查不到就是目前分支。
function defaultPushTarget(here) {
  if (here.cwd === null) return null;
  const upstream = runGit(here.cwd, ["rev-parse", "--symbolic-full-name", `${here.branch ?? ""}@{push}`]);
  const match = /^refs\/remotes\/[^/]+\/(.+)$/.exec(upstream);
  return match ? match[1] : currentBranch(here);
}

function checkTarget(target, here) {
  if (target === null) return [ask("無法判斷目前在哪個分支")];
  const branch = target.replace(/^(refs\/)?heads\//, "");
  const remoteDefault = here.cwd ? runGit(here.cwd, ["symbolic-ref", "--short", "-q", "refs/remotes/origin/HEAD"]) : "";
  const isMain = MAIN_BRANCHES.includes(branch.toLowerCase()) || (branch && remoteDefault === `origin/${branch}`);
  return isMain ? [deny(`不可直接推送到 ${branch},請推到工作分支並開 PR`)] : [];
}

// ---------------------------------------------------------------------------
// gh 規則
// ---------------------------------------------------------------------------

const GH_ASK = {
  "pr merge": "合併 PR 由使用者決定",
  "repo create": "會在 GitHub 建立新的 repo",
  "repo edit": "會改變 repo 設定或公開狀態",
  "repo archive": "會封存 repo",
  "release create": "會對外發布版本",
  "release edit": "會改變已發布的版本",
  "release delete": "會刪除已發布的版本",
  "workflow run": "會觸發部署或自動化流程",
  "secret set": "會改變憑證",
  "secret delete": "會刪除憑證",
  "ssh-key add": "會新增帳號金鑰",
  "gpg-key add": "會新增帳號金鑰",
};

function inspectGh(args) {
  const plain = [];
  let method = "";
  for (let i = 0; i < args.length; i++) {
    const [name, value] = args[i].split(/=(.*)/s);
    if (["-R", "--repo"].includes(name)) i += value === undefined ? 1 : 0;
    else if (["-X", "--method"].includes(name)) method = value ?? args[++i] ?? "";
    else if (/^-X./.test(name)) method = name.slice(2);
    else if (!args[i].startsWith("-")) plain.push(args[i]);
  }
  const key = plain.slice(0, 2).join(" ");
  if (key === "repo delete") return [deny("不可刪除 repo")];
  if (GH_ASK[key]) return [ask(GH_ASK[key])];
  if (plain[0] !== "api") return [];
  if (method.toUpperCase() === "DELETE") return [ask("會透過 GitHub API 刪除資料")];
  const merges = /\/(merge|merges)$/.test(plain[1] ?? "") && !/^(GET)?$/i.test(method);
  if (merges || args.some((w) => /mergePullRequest|enablePullRequestAutoMerge/.test(w))) return [ask("合併 PR 由使用者決定")];
  return [];
}

// ---------------------------------------------------------------------------
// 第三步:讀取輸入、輸出決定。
// ---------------------------------------------------------------------------

export function decide({ tool_name: tool = "", tool_input: input = {}, cwd }) {
  // Bash 與 PowerShell 用 command;context-mode 外掛用 code 或 commands
  const texts = input.commands ?? [input.command ?? input.code];
  if (!Array.isArray(texts) || !texts.length || texts.some((t) => typeof t !== "string")) {
    throw new Error("看不懂的工具輸入");
  }
  const language = String(input.language ?? "").toLowerCase();
  const isPowerShell = /powershell/i.test(tool) || POWERSHELLS.includes(language);
  if (language && !isPowerShell && !["shell", ...SHELLS].includes(language)) {
    // 其他語言不解析語法,只要同時提到 git 與 push 就詢問
    return /\bgit\b[\s\S]{0,60}\bpush\b/.test(texts.join("\n")) ? ask("程式碼裡有 git push,無法判斷推送目標") : null;
  }
  const context = { cwd: cwd ?? process.cwd(), branch: null };
  const verdicts = texts.flatMap((text) => inspect(text, isPowerShell ? "powershell" : "bash", context));
  return verdicts.find((v) => v.decision === "deny") ?? verdicts[0] ?? null;
}

function respond({ decision, reason }) {
  const hookSpecificOutput = {
    hookEventName: "PreToolUse",
    permissionDecision: decision,
    permissionDecisionReason: `[flow 把關] ${reason}`,
  };
  process.stdout.write(JSON.stringify({ hookSpecificOutput }));
}

if (process.argv[1] && import.meta.url === pathToFileURL(process.argv[1]).href) {
  try {
    const verdict = decide(JSON.parse(readFileSync(0, "utf8")));
    if (verdict) respond(verdict);
  } catch (error) {
    // 檢查不了就當作不安全,不可放行
    respond(deny(`檢查失敗,先擋下:${error.message}`));
  }
}
