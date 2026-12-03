import { execFileSync } from "node:child_process";
import { mkdirSync, mkdtempSync, readFileSync, renameSync, rmSync } from "node:fs";
import { join } from "node:path";
import { fileURLToPath } from "node:url";

if (process.platform !== "darwin") {
  console.error("构建 npm 包需要 macOS 上的 Go 和 Apple Command Line Tools。");
  process.exit(1);
}

const root = fileURLToPath(new URL("../", import.meta.url));
const { version } = JSON.parse(readFileSync(join(root, "package.json"), "utf8"));
const buildDir = join(root, "build");
const destination = join(buildDir, "npm-native");
mkdirSync(buildDir, { recursive: true });
const staged = mkdtempSync(join(buildDir, "npm-native-"));
const targets = [
  { node: "arm64", go: "arm64", swift: "arm64" },
  { node: "x64", go: "amd64", swift: "x86_64" },
];

try {
  for (const target of targets) {
    const directory = join(staged, "darwin-" + target.node);
    mkdirSync(directory);
    execFileSync("go", [
      "build", "-trimpath", "-buildvcs=false",
      "-ldflags", "-s -w -X github.com/xiaoan17/seu-cli/internal/cli.Version=" + version,
      "-o", join(directory, "seu-cli"), "./cmd/seu-cli",
    ], {
      cwd: root,
      env: { ...process.env, CGO_ENABLED: "0", GOOS: "darwin", GOARCH: target.go },
      stdio: "inherit",
    });
    execFileSync("xcrun", [
      "--sdk", "macosx", "swiftc", "-O", "-target", target.swift + "-apple-macosx11.0",
      "native/campus.swift", "-o", join(directory, "seu-campus"),
    ], { cwd: root, stdio: "inherit" });
  }
  rmSync(destination, { recursive: true, force: true });
  renameSync(staged, destination);
} finally {
  rmSync(staged, { recursive: true, force: true });
}
