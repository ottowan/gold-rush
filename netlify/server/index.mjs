// Netlify owns the public HTTP listener. Each instance runs one Go room hub.
import { spawn } from "node:child_process";
import { chmodSync, copyFileSync, mkdtempSync, rmSync } from "node:fs";
import { createServer } from "node:http";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { setTimeout as sleep } from "node:timers/promises";
import { createProxyServer } from "http-proxy-3";

export const config = {
  path: ["/api/*", "/ws"],
  includedFiles: ["./bin/*"],
  scale: { max: 1 },
};

const port = "18781";
const target = "http://127.0.0.1:" + port;
const arch = process.arch === "x64" ? "amd64" : process.arch;
const dir = mkdtempSync(join(tmpdir(), "gold-rush-"));
const binary = join(dir, "game");
copyFileSync(new URL("./bin/game-" + arch, import.meta.url), binary);
chmodSync(binary, 0o700);
const child = spawn(binary, [], {
  stdio: "inherit",
  env: {
    PORT: port,
    BIND_HOST: "127.0.0.1",
    PUBLIC_ORIGIN: process.env.PUBLIC_ORIGIN || "",
    BOT_DELAY_MS: process.env.BOT_DELAY_MS || "",
  },
});
process.once("exit", () => {
  child.kill();
  rmSync(binary, { force: true });
});
child.once("exit", () => process.exit(1));

// Do not forward a cold-start request until the engine is accepting traffic.
for (let attempt = 0; ; attempt++) {
  try {
    const response = await fetch(target + "/api/health", { signal: AbortSignal.timeout(500) });
    if ((await response.json()).ok) break;
  } catch {
    // The child may still be binding the loopback port.
  }
  if (attempt >= 80) throw new Error("Go engine startup failed");
  await sleep(50);
}

const proxy = createProxyServer({ target, changeOrigin: false });
const server = createServer((req, res) => {
  proxy.web(req, res, {}, () => {
    if (!res.headersSent) res.writeHead(502);
    res.end();
  });
});
server.on("upgrade", (req, socket, head) => {
  if (req.url !== "/ws") return socket.destroy();
  proxy.ws(req, socket, head, {}, () => socket.destroy());
});
export default server;
