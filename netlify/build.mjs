import { execFileSync } from "node:child_process";
import { mkdirSync } from "node:fs";

function go(args, env = {}) {
  execFileSync("go", args, {
    cwd: "backend",
    env: { ...process.env, ...env },
    stdio: "inherit",
  });
}

go(["test", "./..."]);
mkdirSync("netlify/server/bin", { recursive: true });
for (const arch of ["amd64", "arm64"]) {
  go(["build", "-trimpath", "-ldflags=-s -w", "-o",
    "../netlify/server/bin/game-" + arch, "./cmd/server"],
    { CGO_ENABLED: "0", GOOS: "linux", GOARCH: arch });
}

for (const args of [["ci"], ["run", "lint"], ["test"], ["run", "build"]]) {
  execFileSync(process.execPath, [process.env.npm_execpath, ...args], {
    cwd: "frontend",
    stdio: "inherit",
  });
}
