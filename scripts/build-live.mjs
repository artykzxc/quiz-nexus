import { spawnSync } from "node:child_process";
import { mkdirSync } from "node:fs";

const target = process.argv[2] ?? process.platform;
const windows = target === "win32" || target === "windows";
if (!windows && target !== "linux")
  throw new Error("Expected linux or windows");
function run(command, args, env = {}) {
  const result = spawnSync(command, args, {
    stdio: "inherit",
    env: { ...process.env, ...env },
  });
  if (result.error) throw result.error;
  if (result.status !== 0) process.exit(result.status ?? 1);
}
mkdirSync("bin", { recursive: true });
run(process.execPath, [
  process.env.npm_execpath,
  "run",
  "build",
  "-w",
  "@nexus/live",
]);
if (windows) {
  run(
    "go",
    [
      "build",
      "-trimpath",
      "-tags",
      "desktop,production",
      "-ldflags",
      "-s -w -H windowsgui",
      "-o",
      "bin/QuizNexus.exe",
      "./cmd/desktop",
    ],
    { GOOS: "windows", GOARCH: "amd64", CGO_ENABLED: "0" },
  );
} else {
  run("go", [
    "build",
    "-trimpath",
    "-tags",
    "desktop,production,webkit2_41",
    "-ldflags",
    "-s -w",
    "-o",
    "bin/quiz-nexus",
    "./cmd/desktop",
  ]);
}
