#!/usr/bin/env node
/**
 * Cross-compiles deterministic, static, zero-CGO reai-site-lint binaries for GitHub Releases
 * (macOS arm64/amd64, Linux amd64/arm64, Windows amd64) and writes SHA256SUMS.
 *
 * Usage:
 *   node tools/build-lint-release.mjs --version 1.0.0
 */

import { execFileSync } from "node:child_process";
import { createHash } from "node:crypto";
import { mkdirSync, readFileSync, writeFileSync } from "node:fs";
import path from "node:path";

const args = process.argv.slice(2);
let version = "1.0.0";
for (let i = 0; i < args.length; i++) {
  if (args[i] === "--version" && args[i + 1]) {
    version = /** @type {string} */ (args[++i]).replace(/^lint-v|^v/, "");
  }
}

if (!/^\d+\.\d+\.\d+$/.test(version)) {
  process.stderr.write("Usage: node tools/build-lint-release.mjs --version X.Y.Z\n");
  process.exit(2);
}

const rootDir = path.resolve(import.meta.dirname, "..");
const lintDir = path.join(rootDir, "reai", "lint");
const outDir = path.join(rootDir, "dist", "lint-release");
mkdirSync(outDir, { recursive: true });

const targets = [
  { goos: "darwin", goarch: "arm64", key: "darwin-arm64", ext: "" },
  { goos: "darwin", goarch: "amd64", key: "darwin-amd64", ext: "" },
  { goos: "linux", goarch: "amd64", key: "linux-amd64", ext: "" },
  { goos: "linux", goarch: "arm64", key: "linux-arm64", ext: "" },
  { goos: "windows", goarch: "amd64", key: "win32-x64", ext: ".exe" },
];

/** @type {string[]} */
const sumLines = [];
/** @type {Record<string, { asset: string, sha256: string }>} */
const checksumMap = {};

for (const t of targets) {
  const asset = `reai-site-lint-${t.goos}-${t.goarch}${t.ext}`;
  const outPath = path.join(outDir, asset);
  execFileSync(
    "go",
    [
      "build",
      "-trimpath",
      "-buildvcs=false",
      `-ldflags=-s -w -X main.Version=${version}`,
      "-o",
      outPath,
      ".",
    ],
    {
      cwd: lintDir,
      env: { ...process.env, CGO_ENABLED: "0", GOOS: t.goos, GOARCH: t.goarch },
      stdio: "inherit",
    },
  );
  const sha = createHash("sha256").update(readFileSync(outPath)).digest("hex");
  sumLines.push(`${sha}  ${asset}`);
  checksumMap[t.key] = { asset, sha256: sha };
  process.stdout.write(`Built ${asset} (${sha})\n`);
}

writeFileSync(path.join(outDir, "SHA256SUMS"), `${sumLines.join("\n")}\n`);
writeFileSync(
  path.join(outDir, "checksums.json"),
  `${JSON.stringify({ version, targets: checksumMap }, null, 2)}\n`,
);
process.stdout.write(`\nWrote ${path.join(outDir, "SHA256SUMS")}\n`);
