import { cp, mkdir } from "node:fs/promises";
import { fileURLToPath } from "node:url";
import path from "node:path";
import { spawnSync } from "node:child_process";

export const root = path.resolve(
  path.dirname(fileURLToPath(import.meta.url)),
  "..",
);
export const names = ["storefront"];

export async function build(name) {
  if (!names.includes(name))
    throw new Error(`Choose a template: ${names.join(", ")}`);
  const directory = path.join(root, "templates", name);
  await mkdir(path.join(directory, "public/assets"), { recursive: true });
  for (const file of [
    "catalog-filter-data.js",
    "catalog-filters.js",
    "cart-controls.js",
    "turnstile.js",
  ]) {
    await cp(
      path.join(root, "demo/public/assets", file),
      path.join(directory, "public/assets", file),
    );
  }
  // Publish the same starter implementation as a design on the demo Worker.
  await cp(
    path.join(directory, "public"),
    path.join(root, "demo/public/starter"),
    { recursive: true },
  );
  return directory;
}

if (process.argv[1] === fileURLToPath(import.meta.url)) {
  const [command, selected] = process.argv.slice(2);
  const targets = selected === "all" ? names : [selected];
  for (const name of targets) {
    const cwd = await build(name);
    if (command === "build") continue;
    if (!["dev", "check"].includes(command))
      throw new Error("Usage: examples.mjs build|dev|check <template|all>");
    const args = command === "dev"
      ? ["dev", "--config", path.join(cwd, "wrangler.jsonc")]
      : ["deploy", "--dry-run", "--config", path.join(cwd, "wrangler.jsonc")];
    const result = spawnSync(
      path.join(root, "node_modules/.bin/wrangler"),
      args,
      { cwd: root, stdio: "inherit" },
    );
    if (result.error) throw result.error;
    if (result.status !== 0) process.exit(result.status || 1);
  }
}
