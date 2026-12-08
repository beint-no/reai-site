#!/usr/bin/env node

import { readdir, readFile } from "node:fs/promises";
import path from "node:path";
import { fileURLToPath } from "node:url";

const repositoryRoot = path.resolve(path.dirname(fileURLToPath(import.meta.url)), "..");
const sourceRoots = [
  path.join(repositoryRoot, "reai/sdk"),
  path.join(repositoryRoot, "templates/storefront/src"),
  path.join(repositoryRoot, "templates/static/src"),
  path.join(repositoryRoot, "templates/app/src"),
  path.join(repositoryRoot, "demo/src"),
];
const failures = [];

async function sourceFiles(directory) {
  const entries = await readdir(directory, { withFileTypes: true });
  const files = [];
  for (const entry of entries) {
    if (["node_modules", "public", ".wrangler"].includes(entry.name)) continue;
    const target = path.join(directory, entry.name);
    if (entry.isDirectory()) files.push(...await sourceFiles(target));
    else if (/\.(?:js|mjs)$/.test(entry.name) && !/\.(?:test|type-test)\.(?:js|mjs)$/.test(entry.name)) files.push(target);
  }
  return files;
}

for (const sourceRoot of sourceRoots) {
  for (const file of await sourceFiles(sourceRoot)) {
    const source = await readFile(file, "utf8");
    if (source.includes("/site/v1/")) failures.push(path.relative(repositoryRoot, file));
  }
}

for (const rel of ["templates/storefront/src/worker.js", "demo/src/worker.mjs"]) {
  const src = await readFile(path.join(repositoryRoot, rel), "utf8");
  if (!src.includes("reai/client/index.mjs")) {
    failures.push(`${rel} does not use reai/client`);
  }
}

if (failures.length) {
  throw new Error(`Site API calls must go through the generated client:\n${failures.join("\n")}`);
}

console.log("All storefront Site API calls use the generated client boundary.");
