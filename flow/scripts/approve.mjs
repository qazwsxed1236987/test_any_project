// 自動核准:低風險的 PR 通過檢查與 Claude 審查後直接合併,其餘留言請使用者看。
// 由 .github/workflows/auto-merge.yml 執行,永遠使用 main 上的版本,PR 無法修改審它自己的規則。
//   node flow/scripts/approve.mjs check    判斷這個 PR 能不能自動核准
//   node flow/scripts/approve.mjs finish   依審查結果合併或留言
import { execFileSync } from "node:child_process";
import { appendFileSync, readFileSync } from "node:fs";
import { pathToFileURL } from "node:url";

// 核准規則本身,以及會改變 Claude 行為的檔案,一律由人看;專案設定不能取消
const ALWAYS_HUMAN = [".github/", ".claude/", ".claude-plugin/", "flow/", "CLAUDE.md", "AGENTS.md", ".mcp.json"];
const HOLD_LABEL = "hold"; // 使用者在 PR 加上這個標籤,就不會自動合併

// 規則寫法:結尾是 / 代表整個資料夾;完全沒有 / 代表任何位置的同名檔案;其他是完整路徑。
export function matches(rule, path) {
  const [r, p] = [rule.toLowerCase(), path.toLowerCase()];
  if (r.endsWith("/")) return p.startsWith(r);
  if (!r.includes("/")) return p.split("/").pop() === r;
  return p === r;
}

// 回傳 action:review(交給 Claude 審查)、human(需要人看)、skip(現在不處理)。
export function evaluate({ policy, pr, files, sha }) {
  const result = (action, ...reasons) => ({ action, reasons });
  if (pr.state !== "open") return result("skip", "PR 已關閉");
  if (pr.draft) return result("skip", "還是草稿");
  if (pr.head.sha !== sha) return result("skip", "有更新的提交,等下一次檢查");
  if (pr.base.ref !== pr.base.repo.default_branch) return result("skip", `目標是 ${pr.base.ref},不是主分支`);
  if (pr.labels.some((label) => label.name === HOLD_LABEL)) return result("skip", `有 ${HOLD_LABEL} 標籤`);

  const rules = policy?.needsHuman;
  if (!Array.isArray(rules) || rules.some((rule) => typeof rule !== "string" || !rule)) {
    return result("human", "`.github/approval.json` 的格式不正確");
  }
  if (!files.length || files.length !== pr.changed_files) return result("human", "GitHub 沒有提供完整的檔案清單");

  // 改名時兩個名稱都要看,否則可以先把檔案搬出受保護的資料夾
  const paths = files.flatMap((file) => [file.filename, file.previous_filename].filter(Boolean));
  const hits = [...new Set(paths)].filter((path) => [...ALWAYS_HUMAN, ...rules].some((rule) => matches(rule, path)));
  if (hits.length) return result("human", ...hits.map((path) => `改到 \`${path}\``));
  return result("review", `${files.length} 個檔案都可以自動核准`);
}

// 審查結果缺少或看不懂時,一律當作不能合併。
export function readReview(text) {
  try {
    const review = JSON.parse(text);
    if (["PASS", "FAIL", "BLOCKED"].includes(review?.verdict)) return { summary: "", findings: [], ...review };
  } catch {
    // 往下回傳 BLOCKED
  }
  return { verdict: "BLOCKED", summary: "沒有取得審查結果。請確認 repo 已設定 `CLAUDE_CODE_OAUTH_TOKEN`。", findings: [] };
}

export function reviewComment({ verdict, summary, findings }) {
  const title = { FAIL: "Claude 審查沒有通過", BLOCKED: "Claude 無法完成審查,需要你看" }[verdict];
  const list = findings.map((f) => `- **${f.severity}** \`${f.file}${f.line ? `:${f.line}` : ""}\`:${f.problem}`);
  return [`### ${title}`, summary, ...list].filter(Boolean).join("\n\n");
}

// gh 由外部傳入,測試時才能換成假的 GitHub。
export function run(command, env, gh, policy) {
  const { GITHUB_REPOSITORY: repo, HEAD_SHA: sha } = env;
  const api = (path, ...options) => JSON.parse(gh(["api", ...options, path]));
  // 只留一則留言並持續更新,不洗版
  const comment = (number, body) =>
    gh(["pr", "comment", String(number), "--repo", repo, "--edit-last", "--create-if-none", "--body-file", "-"], body);

  const found = api(`repos/${repo}/commits/${sha}/pulls`).find((p) => p.state === "open" && p.head.sha === sha);
  if (!found) return { action: "skip", reasons: ["這次提交沒有對應的 PR"] };
  const pr = api(`repos/${repo}/pulls/${found.number}`);
  const files = api(`repos/${repo}/pulls/${pr.number}/files?per_page=100`, "--paginate", "--slurp").flat();
  const decision = evaluate({ policy, pr, files, sha });

  if (command === "check" && decision.action === "human") {
    comment(pr.number, `### 這個 PR 需要你看過再合併\n\n${decision.reasons.map((r) => `- ${r}`).join("\n")}`);
  }
  if (command === "finish" && decision.action === "review") {
    const review = readReview(env.REVIEW);
    if (review.verdict === "PASS") {
      // 指定提交編號:審查之後若又有新提交,GitHub 會拒絕合併
      gh(["pr", "merge", String(pr.number), "--repo", repo, "--squash", "--match-head-commit", sha]);
    } else {
      comment(pr.number, reviewComment(review));
    }
  }
  return decision;
}

if (process.argv[1] && import.meta.url === pathToFileURL(process.argv[1]).href) {
  const gh = (args, input) => execFileSync("gh", args, { encoding: "utf8", input, stdio: ["pipe", "pipe", "inherit"] });
  const policy = JSON.parse(readFileSync(".github/approval.json", "utf8"));
  const { action, reasons } = run(process.argv[2], process.env, gh, policy);
  console.log([action, ...reasons].join("\n"));
  if (process.env.GITHUB_OUTPUT) appendFileSync(process.env.GITHUB_OUTPUT, `action=${action}\n`);
}
