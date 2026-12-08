#!/usr/bin/env node
/**
 * Checksum-verified GitHub Release installer/upgrader for @reai/site-sdk.
 * Downloads `reai-site-sdk-v<version>.tar.gz` and `.sha256` from beint-no/reai-site,
 * verifies SHA-256 before extraction, and extracts cleanly into the target site directory.
 *
 * Usage:
 *   node tools/sync-sdk.mjs [--version X.Y.Z] [--dir /path/to/site] [--repo owner/name]
 *
 * When `--version` is omitted, automatically resolves the latest release containing
 * `reai-site-sdk-v<version>.tar.gz` (supporting unified `vX.Y.Z` and legacy `sdk-vX.Y.Z` tags).
 */

import { execFileSync } from "node:child_process";
import { createHash } from "node:crypto";
import { existsSync, mkdtempSync, readdirSync, readFileSync, rmSync, statSync, writeFileSync } from "node:fs";
import os from "node:os";
import path from "node:path";

const args = process.argv.slice(2);
let version = "";
let targetDir = process.cwd();
let repo = "beint-no/reai-site";

for (let i = 0; i < args.length; i++) {
  const a = args[i];
  if (a === "--version" && args[i + 1]) version = /** @type {string} */ (args[++i]).replace(/^sdk-v|^v/, "");
  else if (a === "--dir" && args[i + 1]) targetDir = path.resolve(/** @type {string} */ (args[++i]));
  else if (a === "--repo" && args[i + 1]) repo = /** @type {string} */ (args[++i]);
  else if (a === "-h" || a === "--help") {
    process.stdout.write("Usage: node tools/sync-sdk.mjs [--version X.Y.Z] [--dir path] [--repo owner/name]\n");
    process.exit(0);
  }
}

/**
 * @param {string} targetRepo
 * @returns {Promise<{ version: string, tag: string }>}
 */
async function resolveLatestSdkRelease(targetRepo) {
  /** @type {Record<string, string>} */
  const headers = {
    Accept: "application/vnd.github+json",
    "User-Agent": "reai-sync-sdk",
  };
  const token = process.env.GITHUB_TOKEN || process.env.GH_TOKEN;
  if (token) headers.Authorization = `Bearer ${token}`;
  const res = await fetch(`https://api.github.com/repos/${targetRepo}/releases?per_page=30`, {
    headers,
    signal: AbortSignal.timeout(15_000),
  });
  if (!res.ok) {
    throw new Error(`Failed to query latest release for ${targetRepo}: HTTP ${res.status} (pass --version X.Y.Z explicitly)`);
  }
  const releases = /** @type {Array<{ tag_name?: string, draft?: boolean, prerelease?: boolean, assets?: Array<{ name?: string }> }>} */ (await res.json());
  for (const r of releases) {
    if (r.draft || r.prerelease || typeof r.tag_name !== "string") continue;
    const match = /^(?:sdk-)?v(\d+\.\d+\.\d+)$/.exec(r.tag_name);
    if (!match) continue;
    const ver = /** @type {string} */ (match[1]);
    const expectedArchive = `reai-site-sdk-v${ver}.tar.gz`;
    if (Array.isArray(r.assets) && r.assets.length > 0 && !r.assets.some((a) => a.name === expectedArchive)) {
      continue;
    }
    return { version: ver, tag: r.tag_name };
  }
  throw new Error(`No published SDK release found in ${targetRepo} (pass --version X.Y.Z explicitly)`);
}

let tag = "";
if (!version) {
  const resolved = await resolveLatestSdkRelease(repo);
  version = resolved.version;
  tag = resolved.tag;
}

if (!/^\d+\.\d+\.\d+$/.test(version)) {
  process.stderr.write("Usage: node tools/sync-sdk.mjs [--version X.Y.Z] [--dir path] [--repo owner/name]\n");
  process.exit(2);
}

const archiveName = `reai-site-sdk-v${version}.tar.gz`;
const candidateTags = tag ? [tag] : [`v${version}`, `sdk-v${version}`];

/** @type {Response | null} */
let archiveRes = null;
/** @type {Response | null} */
let shaRes = null;
for (const candidate of candidateTags) {
  const base = `https://github.com/${repo}/releases/download/${candidate}`;
  const [aRes, sRes] = await Promise.all([
    fetch(`${base}/${archiveName}`, { signal: AbortSignal.timeout(30_000) }),
    fetch(`${base}/${archiveName}.sha256`, { signal: AbortSignal.timeout(15_000) }),
  ]);
  if (aRes.ok && sRes.ok) {
    archiveRes = aRes;
    shaRes = sRes;
    break;
  }
  if (aRes.status !== 404 && sRes.status !== 404) {
    archiveRes = aRes;
    shaRes = sRes;
    break;
  }
}

if (!archiveRes || !archiveRes.ok) {
  throw new Error(`Failed to download ${archiveName}: HTTP ${archiveRes?.status ?? 404}`);
}
if (!shaRes || !shaRes.ok) {
  throw new Error(`Failed to download ${archiveName}.sha256: HTTP ${shaRes?.status ?? 404}`);
}

const archiveBytes = new Uint8Array(await archiveRes.arrayBuffer());
const expectedSha = (await shaRes.text()).trim().split(/\s+/)[0]?.toLowerCase() || "";
const actualSha = createHash("sha256").update(archiveBytes).digest("hex");

if (!/^[0-9a-f]{64}$/.test(expectedSha) || actualSha !== expectedSha) {
  throw new Error(`SHA-256 mismatch for ${archiveName}: expected ${expectedSha}, got ${actualSha}`);
}

const tmpDir = mkdtempSync(path.join(os.tmpdir(), "reai-sdk-sync-"));
try {
  const archivePath = path.join(tmpDir, archiveName);
  writeFileSync(archivePath, archiveBytes);
  execFileSync("tar", ["-xzf", archivePath, "-C", targetDir]);

  // Prune stale files under reai/client and reai/sdk that are no longer in the manifest.
  const manifestPath = path.join(targetDir, "reai", "sdk", "manifest.json");
  if (existsSync(manifestPath)) {
    const manifest = JSON.parse(readFileSync(manifestPath, "utf8"));
    const allowed = new Set([
      ...Object.keys(manifest?.files || {}),
      "reai/sdk/manifest.json",
    ]);
    /** @param {string} absDir */
    const prune = (absDir) => {
      if (!existsSync(absDir)) return;
      for (const entry of readdirSync(absDir)) {
        const abs = path.join(absDir, entry);
        const st = statSync(abs);
        if (st.isDirectory()) {
          prune(abs);
          if (readdirSync(abs).length === 0) rmSync(abs, { recursive: true, force: true });
        } else if (st.isFile()) {
          const rel = path.relative(targetDir, abs).split(path.sep).join("/");
          if (!allowed.has(rel)) rmSync(abs, { force: true });
        }
      }
    };
    prune(path.join(targetDir, "reai", "client"));
    prune(path.join(targetDir, "reai", "sdk"));
  }

  process.stdout.write(`Installed @reai/site-sdk v${version} into ${targetDir} (sha256=${actualSha})\n`);
} finally {
  rmSync(tmpDir, { recursive: true, force: true });
}
