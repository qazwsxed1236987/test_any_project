// 自動核准:低風險的 PR 通過驗證與 Claude 審查後直接合併,其餘留言請使用者看。
// 由 .github/workflows/auto-merge.yml 執行,永遠使用 main 上的版本,PR 無法修改審它自己的規則。
//   node flow/scripts/approve.mjs check    判斷這個 PR 能不能自動核准
//   node flow/scripts/approve.mjs finish   依審查結果合併或留言
import { execFileSync } from "node:child_process";
import { appendFileSync, readFileSync } from "node:fs";

// 核准規則本身,以及會改變 Claude 或審查方式的檔案,一律由人看;專案設定不能取消
const ALWAYS_HUMAN = [
  ".github/",
  "flow/",
  ".claude-plugin/",
  "**/.claude/",
  "CLAUDE.md",
  "CLAUDE.local.md",
  "AGENTS.md",
  ".mcp.json",
  ".npmrc",
  ".gitattributes",
  ".gitmodules",
];
const HOLD_LABEL = "hold"; // 使用者在 PR 加上這個標籤,就不會自動合併
const MASS_DELETE = 10; // 一個 PR 刪除這麼多檔案就算大量刪除,一律由人看;專案設定不能取消

// 規則寫法:
//   backend/auth/      這個資料夾裡的所有檔案
//   **/.claude/        任何位置的同名資料夾
//   CLAUDE.md          任何位置的同名檔案
//   *.ps1              任何位置的這種檔案
//   scripts/verify.mjs 完整路徑
export function matches(rule, path) {
  const [r, p] = [rule.toLowerCase(), path.toLowerCase()];
  if (r.startsWith("**/")) return `/${p}`.includes(r.slice(2));
  if (r.startsWith("*.")) return p.endsWith(r.slice(1));
  if (r.endsWith("/")) return p.startsWith(r);
  if (!r.includes("/")) return p.split("/").pop() === r;
  return p === r;
}

// 回傳 action:review(驗證後交給 Claude 審查)、human(需要人看)、skip(現在不處理)。
export function evaluate({ policy, pr, files }) {
  const result = (action, ...reasons) => ({ action, reasons });
  if (pr.state !== "open") return result("skip", "PR 已關閉");
  if (pr.draft) return result("skip", "還是草稿");
  if (pr.head.repo?.full_name !== pr.base.repo.full_name) return result("human", "來自其他 repo 的 PR");
  if (pr.base.ref !== pr.base.repo.default_branch) return result("skip", `目標是 ${pr.base.ref},不是主分支`);
  if (pr.labels.some((label) => label.name.toLowerCase() === HOLD_LABEL)) return result("skip", `有 ${HOLD_LABEL} 標籤`);

  const rules = policy?.needsHuman;
  if (!Array.isArray(rules) || rules.some((rule) => typeof rule !== "string" || !rule)) {
    return result("human", "`.github/approval.json` 的格式不正確");
  }
  if (!files.length || files.length !== pr.changed_files) return result("human", "GitHub 沒有提供完整的檔案清單");

  // 改名時兩個名稱都要看,否則可以先把檔案搬出受保護的資料夾
  const paths = files.flatMap((file) => [file.filename, file.previous_filename].filter(Boolean));
  const hits = [...new Set(paths)].filter((path) => [...ALWAYS_HUMAN, ...rules].some((rule) => matches(rule, path)));
  const reasons = hits.map((path) => `改到 \`${path}\``);
  // 改名的 status 是 renamed,不會算進來。放在最前面,才不會被很長的檔案清單蓋過
  const removed = files.filter((file) => file.status === "removed").length;
  if (removed >= MASS_DELETE) reasons.unshift(`刪除 ${removed} 個檔案(${MASS_DELETE} 個以上一律由人看)`);
  if (reasons.length) return result("human", ...reasons);
  return result("review", `${files.length} 個檔案都可以自動核准`);
}

// 審查結果缺少或看不懂時,一律當作不能合併。
export function readReview(text) {
  let review;
  try {
    review = JSON.parse(text);
  } catch {
    review = null;
  }
  if (!["PASS", "FAIL", "BLOCKED"].includes(review?.verdict)) {
    const summary = "沒有取得審查結果。請確認已設定 `CLAUDE_CODE_OAUTH_TOKEN`,或查看 Actions 的紀錄。";
    return { verdict: "BLOCKED", summary, findings: [] };
  }
  const findings = Array.isArray(review.findings) ? review.findings : [];
  // 結論和問題清單互相矛盾時,以問題為準
  const contradicts = review.verdict === "PASS" && findings.some((f) => f.severity === "高");
  return { summary: review.summary ?? "", findings, verdict: contradicts ? "FAIL" : review.verdict };
}

export function reviewComment({ verdict, summary, findings }) {
  const title = {
    PASS: "Claude 審查通過,已自動合併",
    FAIL: "Claude 審查沒有通過",
    BLOCKED: "Claude 無法完成審查,需要你看",
  }[verdict];
  const list = findings.map((f) => `- **${f.severity}** \`${f.file}${f.line ? `:${f.line}` : ""}\`:${f.problem}`);
  return [`### ${title}`, summary, list.join("\n")].filter(Boolean).join("\n\n");
}

// gh 由外部傳入,測試時才能換成假的 GitHub。
export function run(command, env, gh, policy) {
  const { GITHUB_REPOSITORY: repo, PR_NUMBER: number, HEAD_SHA: reviewed, BASE_SHA: verified } = env;
  const api = (path, ...options) => JSON.parse(gh(["api", ...options, `repos/${repo}/${path}`]));
  // 只留一則留言並持續更新,不洗版
  const comment = (body) =>
    gh(["pr", "comment", number, "--repo", repo, "--edit-last", "--create-if-none", "--body-file", "-"], body);

  const pr = api(`pulls/${number}`);
  const files = api(`pulls/${number}/files?per_page=100`, "--paginate", "--slurp").flat();
  const decision = { ...evaluate({ policy, pr, files }), head: pr.head.sha };

  if (command === "check" && decision.action === "human") {
    comment(`### 這個 PR 需要你看過再合併\n\n${decision.reasons.map((r) => `- ${r}`).join("\n")}`);
  }
  if (command === "finish" && decision.action === "review") {
    if (pr.head.sha !== reviewed) return { ...decision, action: "skip", reasons: ["審查後又有新提交,等下一次"] };
    if (!verified) return { ...decision, action: "skip", reasons: ["沒有驗證時的主分支紀錄,不合併"] };
    const review = readReview(env.REVIEW);
    if (review.verdict === "PASS" && api(`git/ref/heads/${pr.base.ref}`).object.sha !== verified) {
      // 驗證期間主分支又前進了,兩邊合在一起還沒測過,所以整個重來
      gh(["workflow", "run", "auto-merge.yml", "--repo", repo, "--ref", pr.base.ref, "-f", `pr=${number}`]);
      return { ...decision, action: "skip", reasons: ["主分支已更新,重新驗證"] };
    }
    if (review.verdict === "PASS") {
      // 指定提交編號:若在這一刻又有新提交,GitHub 會拒絕合併
      gh(["pr", "merge", number, "--repo", repo, "--squash", "--match-head-commit", reviewed]);
      // Actions 自己合併時不會觸發 push 的驗證,所以要主動要求
      gh(["workflow", "run", "verify.yml", "--repo", repo, "--ref", pr.base.ref]);
    }
    if (review.verdict !== "PASS" || review.findings.length) comment(reviewComment(review));
  }
  return decision;
}

// 被測試匯入時 import.meta.main 是 false,不會執行
if (import.meta.main) {
  const gh = (args, input) =>
    execFileSync("gh", args, { encoding: "utf8", input, stdio: ["pipe", "pipe", "inherit"], maxBuffer: 64 * 1024 * 1024 });
  const policy = JSON.parse(readFileSync(".github/approval.json", "utf8"));
  const { action, reasons, head } = run(process.argv[2], process.env, gh, policy);
  console.log([action, ...reasons].join("\n"));
  if (process.argv[2] === "check") appendFileSync(process.env.GITHUB_OUTPUT, `action=${action}\nhead=${head}\n`);
}
