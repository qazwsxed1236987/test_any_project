// 檢查外掛內容,並由 rules/global.md 產生雲端環境的啟動腳本。
//   node flow/scripts/build.mjs          檢查並產生 dist/cloud-setup.sh
//   node flow/scripts/build.mjs --check  只檢查;產生的檔案過期也算失敗
import { existsSync, mkdirSync, readdirSync, readFileSync, writeFileSync } from "node:fs";
import { dirname, join } from "node:path";
import { fileURLToPath } from "node:url";

const root = join(dirname(fileURLToPath(import.meta.url)), "..");
// Windows 取出檔案時可能換成 CRLF,雲端的 bash 只接受 LF
const read = (path) => readFileSync(join(root, path), "utf8").replaceAll("\r\n", "\n");

const END = "FLOW_RULES_END";
const SETUP_LIMIT = 64 * 1024; // 雲端環境的啟動腳本檔案上限
const CONTEXT_LIMIT = 10_000; // Hook 能帶入的字數上限,超過時 Claude 只會看到前 2,000 字的預覽
const output = "dist/cloud-setup.sh";
// 雲端啟動時讀這裡的最新規則;搬到別的 repo 時要一起改
const RULES_URL = "https://raw.githubusercontent.com/qazwsxed1236987/test_any_project/main/flow/rules/global.md";
const problems = [];

const { name, version } = JSON.parse(read(".claude-plugin/plugin.json"));
const rules = read("rules/global.md");

// 角色:檔案格式正確,而且規則引用的角色都存在
const roles = readdirSync(join(root, "skills"));
for (const role of roles) {
  const head = /^---\nname: (.+)\ndescription: (.+)\n---\n/.exec(read(`skills/${role}/SKILL.md`));
  if (!head) problems.push(`skills/${role}/SKILL.md 的開頭格式不正確`);
  else if (head[1] !== role) problems.push(`skills/${role}/SKILL.md 的 name 是 ${head[1]},和資料夾不同`);
}
for (const [, plugin, role] of rules.matchAll(/`([a-z-]+):([a-z-]+)`/g)) {
  if (plugin !== name || !roles.includes(role)) problems.push(`規則引用的 ${plugin}:${role} 不存在`);
}

// Hook:指到的檔案存在,而且把關失敗時會擋下
const events = JSON.parse(read("hooks/hooks.json")).hooks;
if (!events.PreToolUse?.length) problems.push("hooks.json 沒有把關用的 PreToolUse");
for (const [event, groups] of Object.entries(events)) {
  for (const hook of groups.flatMap((group) => group.hooks)) {
    const script = hook.args[0].replace("${CLAUDE_PLUGIN_ROOT}/", "");
    if (!existsSync(join(root, script))) problems.push(`Hook 指到不存在的檔案 ${script}`);
    if (event === "PreToolUse" && hook.onFailure !== "block") problems.push("把關的 Hook 必須設定 onFailure: block,否則出錯時會放行");
  }
}

// 留 200 字給 hooks/rules.mjs 加的說明
if (rules.length > CONTEXT_LIMIT - 200) problems.push(`規則有 ${rules.length} 字,超過外掛能帶入的上限`);

if (rules.includes(END)) problems.push(`規則內不可出現 ${END},會提早結束啟動腳本`);
const setup = `#!/bin/bash
# 由 flow/scripts/build.mjs 產生,請勿手動修改。版本 ${version}
# 用途:讓雲端環境的每個 session 都載入同一份全域規則。
# 先寫好內嵌的版本,再換成 main 上的最新版。讀不到就留著內嵌的,不可以讓 session 開不起來。
# timeout 限制總時間:伺服器可以要求 curl 等很久再重試,而超過約五分鐘雲端就不會存快取。
set -e
mkdir -p ~/.claude
cd ~/.claude
cat > CLAUDE.md <<'${END}'
<!-- ${name} ${version} 內嵌版本 -->
${rules.trimEnd()}
${END}

if timeout 40 curl -fsSL --retry 2 --max-time 10 -o latest.md ${RULES_URL}; then
  mv latest.md CLAUDE.md
  echo "全域規則:已換成 main 上的最新版"
else
  echo "全域規則:讀不到最新版,使用內嵌的 ${version}"
fi
`;
if (Buffer.byteLength(setup) > SETUP_LIMIT) problems.push("啟動腳本超過 64 KB 上限");

if (process.argv.includes("--check")) {
  if (!existsSync(join(root, output)) || read(output) !== setup) problems.push(`${output} 已過期,請執行 node flow/scripts/build.mjs`);
} else if (!problems.length) {
  mkdirSync(join(root, "dist"), { recursive: true });
  writeFileSync(join(root, output), setup);
}

if (problems.length) {
  console.error(problems.map((p) => `✘ ${p}`).join("\n"));
  process.exit(1);
}
console.log(`✔ ${name} ${version}:${roles.length} 個角色、規則 ${Buffer.byteLength(rules)} bytes、啟動腳本 ${Buffer.byteLength(setup)} bytes`);
