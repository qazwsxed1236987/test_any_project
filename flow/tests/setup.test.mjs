// 執行:node --test "flow/tests/*.test.mjs"
// 用 bash 實際執行 dist/cloud-setup.sh。只換掉規則的網址與等待上限,家目錄用暫存資料夾,不會碰到真正的 ~/.claude。
import assert from "node:assert/strict";
import { execFile, execFileSync } from "node:child_process";
import { mkdtempSync, readFileSync, rmSync, writeFileSync } from "node:fs";
import { createServer } from "node:http";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { after, before, test } from "node:test";
import { promisify } from "node:util";

const script = readFileSync(new URL("../dist/cloud-setup.sh", import.meta.url), "utf8");
const rulesUrl = /https:\/\/raw\.githubusercontent\.com\/[\w.-]+\/[\w.-]+\/main\/flow\/rules\/global\.md(?=;)/.exec(script)?.[0];
assert.ok(rulesUrl, "啟動腳本要讀 main 上的 flow/rules/global.md");
const LATEST = "# 最新規則\n";

// Windows 的 bash 跟著 Git 安裝,不一定在 PATH 上
const gitCore = () => execFileSync("git", ["--exec-path"], { encoding: "utf8" }).trim();
const bash = process.platform === "win32" ? join(gitCore(), "../../../bin/bash.exe") : "bash";

let server;
let site;
before(async () => {
  server = createServer((request, response) => {
    if (request.url === "/latest") return response.end(LATEST);
    if (request.url === "/busy") return response.writeHead(429, { "Retry-After": 60 }).end();
    if (request.url === "/broken") {
      response.writeHead(200, { "Content-Length": 999 });
      return response.write("# 只有一半\n", () => response.destroy());
    }
    response.writeHead(404).end("404: Not Found");
  });
  await new Promise((done) => server.listen(0, "127.0.0.1", done));
  site = `http://127.0.0.1:${server.address().port}`;
});
after(() => server.close());

// 執行啟動腳本,回傳寫好的規則。腳本失敗(結束碼不是 0)時會丟出錯誤。
async function setUp(url) {
  const home = mkdtempSync(join(tmpdir(), "flow-setup-"));
  try {
    writeFileSync(join(home, "setup.sh"), script.replace(rulesUrl, url).replace("timeout 40", "timeout 3"));
    const env = { ...process.env, HOME: home, no_proxy: "127.0.0.1" };
    await promisify(execFile)(bash, ["setup.sh"], { cwd: home, env, timeout: 20_000 });
    return readFileSync(join(home, ".claude", "CLAUDE.md"), "utf8");
  } finally {
    rmSync(home, { recursive: true, force: true });
  }
}

test("讀得到時使用 main 上的最新規則", async () => {
  assert.equal(await setUp(`${site}/latest`), LATEST);
});

for (const [name, url] of [
  ["連不上網路", () => "http://127.0.0.1:1/latest"],
  ["檔案不存在", () => `${site}/missing`],
  ["傳到一半斷線", () => `${site}/broken`],
  ["伺服器要求等很久再重試", () => `${site}/busy`],
]) {
  test(`${name}時改用內嵌的規則,而且腳本不會失敗`, async () => {
    const rules = readFileSync(new URL("../rules/global.md", import.meta.url), "utf8").replaceAll("\r\n", "\n");
    const [mark, ...body] = (await setUp(url())).split("\n");
    assert.match(mark, /內嵌版本/);
    assert.equal(body.join("\n"), rules);
  });
}
