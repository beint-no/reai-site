#!/usr/bin/env node
/**
 * Zero-dependency runner for the single Go `reai-site-lint` binary.
 *
 * Resolution order:
 *   1. REAI_SITE_LINT_BIN env var (explicit binary override)
 *   2. Local Go source at reai/lint/main.go (when inside reai-site)
 *   3. Cached SHA-256-verified static binary in ~/.cache/reai-site-lint/v<version>/
 *   4. Auto-download pinned binary from beint-no/reai-site GitHub Releases (SHA-256 verified)
 *
 * No Go toolchain or vendored linter code is required in customer site repos.
 */

import { spawnSync } from "node:child_process";
import { createHash } from "node:crypto";
import { chmodSync, existsSync, mkdirSync, readFileSync, renameSync, writeFileSync } from "node:fs";
import os from "node:os";
import path from "node:path";

const LINT_VERSION = "2.13.0";
const LINT_REPO = "beint-no/reai-site";

/** @type {Record<string, { asset: string, sha256: string }>} */
const TARGETS = {
  "darwin-arm64": {
    asset: "reai-site-lint-darwin-arm64",
    sha256: "9a23287cbddc9d979227d5d3007889b00418eb98cdc969cb31302ef7343fd922",
  },
  "darwin-x64": {
    asset: "reai-site-lint-darwin-amd64",
    sha256: "ab7cfab2e0446b8647037ff090b04561935787ec41da7587eb5e3a2350b59ab0",
  },
  "linux-x64": {
    asset: "reai-site-lint-linux-amd64",
    sha256: "fe10d3516300df8ae3a60379c169013e980691aca900d2f0accafdac76085bf5",
  },
  "linux-arm64": {
    asset: "reai-site-lint-linux-arm64",
    sha256: "b887ceae11fc58c3a65e7a183391594dbda7798f49d134f162e2bb871580e73d",
  },
  "win32-x64": {
    asset: "reai-site-lint-windows-amd64.exe",
    sha256: "56e52f1fff9d98bcfdd4f166dca9706f0dd9ccdd573b8208e1935d6b93030773",
  },
};

const userArgs = process.argv.slice(2);
const hasTargetFlag = userArgs.some((a) =>
  a === "-dir" || a === "--dir" || a.startsWith("-dir=") || a.startsWith("--dir=") ||
  a === "-root" || a === "--root" || a.startsWith("-root=") || a.startsWith("--root=") ||
  a === "-list-rules" || a === "--list-rules" || a === "-version" || a === "--version" || a === "-h" || a === "--help",
);
const lintArgs = hasTargetFlag ? userArgs : ["-dir", process.cwd(), ...userArgs];

/** @param {string} cmd @param {string[]} args */
function execAndExit(cmd, args) {
  const res = spawnSync(cmd, args, { stdio: "inherit" });
  if (res.error) throw res.error;
  process.exit(res.status ?? 1);
}

/** @param {Uint8Array} bytes */
function sha256(bytes) {
  return createHash("sha256").update(bytes).digest("hex");
}

if (process.env.REAI_SITE_LINT_BIN) {
  execAndExit(process.env.REAI_SITE_LINT_BIN, lintArgs);
}

const repoRoot = path.resolve(import.meta.dirname, "..");
const localGoDir = path.join(repoRoot, "reai", "lint");
if (existsSync(path.join(localGoDir, "main.go"))) {
  const goArgs = lintArgs.map((a, i, arr) => {
    const prev = arr[i - 1];
    if (prev === "-dir" || prev === "--dir" || prev === "-root" || prev === "--root" || prev === "-rendered-html" || prev === "--rendered-html") {
      return path.resolve(a);
    }
    return a;
  });
  const res = spawnSync("go", ["-C", localGoDir, "run", ".", ...goArgs], { stdio: "inherit" });
  if (!res.error) process.exit(res.status ?? 1);
}

const platformKey = `${process.platform}-${process.arch}`;
const target = TARGETS[platformKey];
if (!target) {
  process.stderr.write(`reai-site-lint: unsupported platform ${platformKey} (set REAI_SITE_LINT_BIN or install Go)\n`);
  process.exit(2);
}

const cacheBase = process.env.XDG_CACHE_HOME || path.join(os.homedir(), ".cache");
const cacheDir = path.join(cacheBase, "reai-site-lint", `v${LINT_VERSION}`);
const binPath = path.join(cacheDir, target.asset);

let ready = false;
if (existsSync(binPath)) {
  if (sha256(readFileSync(binPath)) === target.sha256) {
    ready = true;
  }
}

if (!ready) {
  const url = `https://github.com/${LINT_REPO}/releases/download/v${LINT_VERSION}/${target.asset}`;
  const response = await fetch(url, { signal: AbortSignal.timeout(30_000) });
  if (!response.ok) {
    throw new Error(`Failed to download ${url}: HTTP ${response.status}`);
  }
  const bytes = new Uint8Array(await response.arrayBuffer());
  const actualSha = sha256(bytes);
  if (actualSha !== target.sha256) {
    throw new Error(`SHA-256 mismatch for ${target.asset}: expected ${target.sha256}, got ${actualSha}`);
  }
  mkdirSync(cacheDir, { recursive: true });
  const tmpPath = `${binPath}.${process.pid}.tmp`;
  writeFileSync(tmpPath, bytes);
  if (process.platform !== "win32") chmodSync(tmpPath, 0o755);
  renameSync(tmpPath, binPath);
}

execAndExit(binPath, lintArgs);
