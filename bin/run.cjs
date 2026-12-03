"use strict";

const { spawnSync } = require("node:child_process");
const { constants } = require("node:os");
const path = require("node:path");

module.exports = function run(name) {
  if (process.platform !== "darwin" || !["arm64", "x64"].includes(process.arch)) {
    console.error("seu-cli 支持 macOS 的 Apple Silicon 和 Intel。");
    process.exitCode = 1;
    return;
  }
  const binary = path.join(__dirname, "..", "build", "npm-native", "darwin-" + process.arch, name);
  const result = spawnSync(binary, process.argv.slice(2), { stdio: "inherit" });
  if (result.error) {
    console.error("无法启动 " + name + "（" + result.error.code + "）。");
  }
  const signal = result.signal && constants.signals[result.signal];
  process.exitCode = result.status ?? (signal ? 128 + signal : 1);
};
