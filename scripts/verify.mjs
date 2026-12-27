// 專案驗證:打包前端 → 檢查並測試後端 → 啟動真正的伺服器走一遍點餐流程。
//   node scripts/verify.mjs
// Windows、macOS、Linux 都能執行。資料庫放在系統暫存資料夾,不會碰到 data/ 的正式資料。
import assert from "node:assert/strict";
import { spawn } from "node:child_process";
import { randomBytes } from "node:crypto";
import { existsSync, mkdtempSync, rmSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { fileURLToPath } from "node:url";

const root = fileURLToPath(new URL("..", import.meta.url));
const backend = join(root, "backend");
const frontend = join(root, "frontend");
const temp = mkdtempSync(join(tmpdir(), "snackpos-verify-"));
const windows = process.platform === "win32";
const server = join(temp, windows ? "snackpos.exe" : "snackpos");

// 剛安裝完 Go 時 PATH 可能還沒更新,和 scripts/common.ps1 一樣再找預設位置
const defaultGo = "C:\\Program Files\\Go\\bin\\go.exe";
const go = windows && existsSync(defaultGo) ? defaultGo : "go";

function run(command, args, options) {
  return new Promise((done, fail) => {
    const child = spawn(command, args, { stdio: ["ignore", "pipe", "pipe"], ...options });
    let output = "";
    child.stdout.on("data", (d) => (output += d));
    child.stderr.on("data", (d) => (output += d));
    child.on("error", (error) => fail(new Error(`無法執行 ${command}:${error.message}`)));
    child.on("close", (code) => {
      if (code === 0) done(output);
      else fail(new Error(`${command} ${args.join(" ")}(結束碼 ${code})\n${output.trim().split("\n").slice(-30).join("\n")}`));
    });
  });
}

async function step(name, work) {
  const start = performance.now();
  const seconds = () => `${((performance.now() - start) / 1000).toFixed(1)} 秒`;
  try {
    const note = await work();
    console.log(`✔ ${name}(${seconds()})${note ? `:${note}` : ""}`);
  } catch (error) {
    console.log(`✘ ${name}(${seconds()})\n${error.message}`);
    throw error;
  }
}

// 啟動伺服器,從畫面輸出讀到連接埠與首次設定代碼。
function startServer() {
  const args = ["-addr", "127.0.0.1:0", "-db", join(temp, "data", "verify.db"), "-backup-interval", "0"];
  const child = spawn(server, args, { cwd: temp, stdio: ["ignore", "pipe", "pipe"] });
  const closed = new Promise((done) => child.on("close", done));
  const ready = new Promise((done, fail) => {
    let output = "";
    const giveUp = (why) => fail(new Error(`${why}\n${output}`));
    const timer = setTimeout(() => giveUp("伺服器 20 秒內沒有啟動完成"), 20_000);
    const read = (d) => {
      output += d;
      const port = /http:\/\/localhost:(\d+)/.exec(output)?.[1];
      const code = /設定代碼:\s+([A-Z0-9]{4}-[A-Z0-9]{4})/.exec(output)?.[1];
      if (!port || !code) return;
      clearTimeout(timer);
      done({ url: `http://127.0.0.1:${port}`, code });
    };
    child.stdout.on("data", read);
    child.stderr.on("data", read);
    closed.then((status) => {
      clearTimeout(timer);
      giveUp(`伺服器提早結束(結束碼 ${status})`);
    });
  });
  const stop = async () => {
    child.kill();
    await closed;
  };
  return { ready, stop };
}

// 走一遍真正的流程:首次設定 → 看菜單 → 外帶點餐 → 廚房看得到 → 結束。
async function orderFlow({ url, code }) {
  let cookie = "";
  const call = async (method, path, body) => {
    const response = await fetch(url + path, {
      method,
      headers: { cookie, ...(body && { "content-type": "application/json" }) },
      body: body && JSON.stringify(body),
      signal: AbortSignal.timeout(10_000),
    });
    cookie = response.headers.getSetCookie()[0]?.split(";")[0] ?? cookie;
    const text = await response.text();
    const isJson = response.headers.get("content-type")?.includes("json");
    return { status: response.status, text, data: isJson ? JSON.parse(text) : null };
  };
  const expect = (result, status, what) => {
    assert.equal(result.status, status, `${what}:預期 ${status},實際 ${result.status} ${result.text.slice(0, 200)}`);
    return result.data;
  };

  const page = await call("GET", "/");
  assert.ok(page.status === 200 && page.text.includes('id="app"'), "首頁沒有載入打包後的前端");
  expect(await call("GET", "/api/menu"), 401, "未登入不可看菜單");

  const password = randomBytes(12).toString("hex");
  const manager = { username: "verify", displayName: "驗證", password };
  expect(await call("POST", "/api/auth/setup", { ...manager, code: "0000-0000" }), 403, "錯誤的設定代碼要拒絕");
  const setup = await call("POST", "/api/auth/setup", { ...manager, code });
  assert.ok(setup.status < 300, `首次設定失敗:${setup.status} ${setup.text}`);

  const menu = expect(await call("GET", "/api/menu"), 200, "登入後看菜單");
  const item = menu.items.find((m) => m.available);
  assert.ok(item, "菜單沒有可點的餐點");

  const order = { type: "takeout", tableId: null, guests: 1, note: "", items: [{ menuItemId: item.id, qty: 2, note: "" }] };
  const created = await call("POST", "/api/orders", order);
  assert.ok(created.status < 300, `點餐失敗:${created.status} ${created.text}`);
  const saved = expect(await call("GET", `/api/orders/${created.data.id}`), 200, "讀回訂單");
  assert.equal(saved.total, item.price * 2, "訂單金額不正確");

  const kitchen = await call("GET", "/api/kitchen");
  assert.ok(kitchen.status === 200 && kitchen.text.includes(item.name), "廚房畫面看不到剛才的餐點");

  const empty = await call("POST", "/api/orders", { ...order, items: [] });
  assert.ok(empty.status >= 400 && empty.status < 500, `空白訂單應該被拒絕,實際 ${empty.status}`);
  return `${item.name} × 2 = ${saved.total} 元`;
}

let failed = false;
try {
  if (!existsSync(join(frontend, "node_modules"))) {
    await step("安裝前端套件", () => run("npm ci", [], { cwd: frontend, shell: true }).then(() => ""));
  }
  // 前端要先打包:後端編譯時會把打包結果嵌進執行檔
  const vite = join("node_modules", "vite", "bin", "vite.js");
  await step("打包前端", () => run(process.execPath, [vite, "build"], { cwd: frontend }).then(() => ""));

  const results = await Promise.allSettled([
    step("後端靜態檢查", () => run(go, ["vet", "./..."], { cwd: backend }).then(() => "")),
    step("後端測試", () =>
      run(go, ["test", "./..."], { cwd: backend }).then((out) => `${out.match(/^ok\s/gm)?.length ?? 0} 個套件通過`),
    ),
    step("編譯伺服器", () => run(go, ["build", "-o", server, "./cmd/server"], { cwd: backend }).then(() => "")),
  ]);
  if (results.some((r) => r.status === "rejected")) throw new Error("後端檢查沒有通過");

  await step("實際點餐流程", async () => {
    const { ready, stop } = startServer();
    try {
      return await orderFlow(await ready);
    } finally {
      await stop();
    }
  });
} catch {
  failed = true; // 細節已由 step 印出
} finally {
  rmSync(temp, { recursive: true, force: true, maxRetries: 5, retryDelay: 200 });
}
console.log(failed ? "\n驗證失敗" : "\n全部通過");
process.exitCode = failed ? 1 : 0;
