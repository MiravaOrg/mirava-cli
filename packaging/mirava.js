#!/usr/bin/env node
"use strict";

// Launcher for the mirava binary. The real binary lives in a per-platform
// package (see optionalDependencies in package.json); npm installs only the
// one matching this machine's OS and CPU.

const { spawnSync } = require("child_process");

const isWindows = process.platform === "win32";
const key = `${process.platform}-${process.arch}`;

const packages = {
  "linux-x64": "mirava-cli-linux-x64",
  "linux-arm64": "mirava-cli-linux-arm64",
  "darwin-x64": "mirava-cli-darwin-x64",
  "darwin-arm64": "mirava-cli-darwin-arm64",
  "win32-x64": "mirava-cli-win32-x64",
  "win32-arm64": "mirava-cli-win32-arm64",
};

const pkg = packages[key];
if (!pkg) {
  console.error(`mirava: unsupported platform ${key}`);
  process.exit(1);
}

let binPath;
try {
  binPath = require.resolve(`${pkg}/bin/mirava${isWindows ? ".exe" : ""}`);
} catch (err) {
  console.error(
    `mirava: could not find the binary package ${pkg}. ` +
      "Try reinstalling with: npm install -g mirava-cli"
  );
  process.exit(1);
}

const result = spawnSync(binPath, process.argv.slice(2), { stdio: "inherit" });
if (result.error) {
  console.error(`mirava: ${result.error.message}`);
  process.exit(1);
}
process.exit(result.status === null ? 1 : result.status);
