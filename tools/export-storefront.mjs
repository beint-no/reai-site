import { cp, mkdir, readFile, rm, stat, writeFile } from "node:fs/promises";
import { fileURLToPath } from "node:url";
import path from "node:path";
import { build, root } from "./examples.mjs";

export const TEMPLATE_NAMES = ["storefront", "static", "app"];

/**
 * Materialize a standalone site repository from `templates/<name>/template.json`.
 * This is the exact same manifest used by ReAI's managed site provisioner.
 *
 * @param {string} name
 * @param {string} destination
 */
export async function exportStorefront(name, destination) {
  if (!TEMPLATE_NAMES.includes(name)) {
    throw new Error(`Unknown template "${name}". Choose one of: ${TEMPLATE_NAMES.join(", ")}`);
  }
  if (!destination || !path.isAbsolute(destination)) {
    throw new Error("Destination must be an absolute path to a new directory.");
  }
  if (name === "storefront") {
    await build("storefront");
  }

  const manifestPath = path.join(root, "templates", name, "template.json");
  const manifest = JSON.parse(await readFile(manifestPath, "utf8"));

  // mkdir without recursive prevents overwriting any existing checkout or files.
  await mkdir(destination);
  try {
    for (const entry of manifest.copy || []) {
      const src = path.join(root, entry.from);
      const dst = entry.to ? path.join(destination, entry.to) : destination;
      const st = await stat(src);
      if (st.isDirectory()) {
        await mkdir(dst, { recursive: true });
        await cp(src, dst, { recursive: true });
        for (const excl of entry.exclude || []) {
          await rm(path.join(dst, excl), { recursive: true, force: true });
        }
      } else {
        await mkdir(path.dirname(dst), { recursive: true });
        await cp(src, dst);
      }
    }

    for (const rule of manifest.replace || []) {
      const targetPath = path.join(destination, rule.file);
      const content = await readFile(targetPath, "utf8");
      await writeFile(targetPath, content.replaceAll(rule.from, rule.to));
    }

    return destination;
  } catch (error) {
    // Only clean up the new directory created by this invocation.
    await rm(destination, { recursive: true, force: true });
    throw error;
  }
}

if (process.argv[1] === fileURLToPath(import.meta.url)) {
  const [name, destination] = process.argv.slice(2);
  console.log(await exportStorefront(name, destination));
}
