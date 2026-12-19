import test from "node:test";
import assert from "node:assert/strict";
import { spawnSync } from "node:child_process";
import { mkdtemp, readFile, readdir, rm } from "node:fs/promises";
import os from "node:os";
import path from "node:path";
import { exportStorefront, TEMPLATE_NAMES } from "./export-storefront.mjs";

test("exports a standalone site without a parent dependency or demo catalog", async () => {
  const parent = await mkdtemp(path.join(os.tmpdir(), "reai-export-"));
  try {
    const destination = path.join(parent, "client");
    await exportStorefront("storefront", destination);
    const worker = await readFile(
      path.join(destination, "src/worker.js"),
      "utf8",
    );
    assert.match(worker, /\.\.\/reai\/client\/index\.mjs/);
    assert.doesNotMatch(worker, /\.\.\/\.\.\/reai/);
    assert.match(worker, /\.\/catalog-filters\.mjs/);
    assert.doesNotMatch(worker, /\.\.\/\.\.\/demo/);
    const filters = await readFile(
      path.join(destination, "src/catalog-filters.mjs"),
      "utf8",
    );
    assert.match(filters, /\.\.\/public\/assets\/catalog-filter-data\.js/);
    for (const asset of ["catalog-filters.js", "catalog-filter-data.js", "cart-controls.js"]) {
      assert.equal(
        await readFile(path.join(destination, "public/assets", asset), "utf8"),
        await readFile(
          new URL(`../demo/public/assets/${asset}`, import.meta.url),
          "utf8",
        ),
      );
    }
    await assert.rejects(readdir(path.join(destination, "demo")));
    await assert.rejects(readFile(path.join(destination, "LICENSE")));
    await assert.rejects(
      readdir(path.join(destination, "public/assets/famme")),
    );
    const assets = await readdir(path.join(destination, "public/assets"));
    assert.ok(!assets.some((name) => /checkout-lab|ux-notes|fashion/.test(name)));
    const catalogContext = await readFile(
      path.join(destination, "public/assets/catalog-context.js"),
      "utf8",
    );
    assert.doesNotMatch(catalogContext, /famme|designs\//);
    const pkg = JSON.parse(
      await readFile(path.join(destination, "package.json"), "utf8"),
    );
    assert.equal(pkg.devDependencies.wrangler, "4.176.0");
    assert.deepEqual(pkg.engines, { node: ">=26.15.1", npm: ">=12.2.3" });
    assert.equal(pkg.packageManager, "npm@12.2.3");
    assert.equal((await readFile(path.join(destination, ".nvmrc"), "utf8")).trim(), "26.15.1");
    assert.equal(pkg.devEngines.runtime.version, pkg.engines.node);
    assert.equal(pkg.devEngines.packageManager.version, pkg.engines.npm);
    assert.equal(pkg.overrides, undefined);
    assert.equal(pkg.allowScripts["workerd@1.20261216.1"], true);
    assert.match(pkg.scripts.check, /node --test src\/\*\.test\.js/);
    assert.doesNotMatch(pkg.scripts.check, /reai\/client\/\*\.test\.mjs/);
    assert.match(pkg.scripts.check, /npm run check:rendered/);
    assert.match(pkg.scripts.check, /wrangler deploy --dry-run/);
    assert.equal(pkg.scripts["check:rendered"], "node tools/check-rendered.mjs");
    const wrangler = JSON.parse(
      await readFile(path.join(destination, "wrangler.jsonc"), "utf8"),
    );
    assert.equal(wrangler.compatibility_date, "2026-12-16");
    assert.deepEqual(wrangler.observability, {
      enabled: true,
      traces: { enabled: true, head_sampling_rate: 0.1 },
    });
    assert.equal(wrangler.previews?.vars?.CHECKOUT_ENABLED, "false");
    assert.match(worker, /CHECKOUT_ENABLED/);
    assert.match(worker, /Disallow: \//);
    const dependabot = await readFile(
      path.join(destination, ".github/dependabot.yml"),
      "utf8",
    );
    assert.match(dependabot, /cronjob: 0 4 1 1,7 \*/);
    assert.match(dependabot, /patterns:\n\s+- '\*'/);
    assert.match(worker, /newsletter\/subscribe/);
    assert.match(worker, /stock\/subscribe/);
    const exportedClient = await readdir(path.join(destination, "reai/client"));
    assert.ok(exportedClient.includes("index.mjs"));
    assert.ok(!exportedClient.includes("client.test.mjs"));
    const exportedSdk = await readdir(path.join(destination, "reai/sdk"));
    assert.ok(exportedSdk.includes("manifest.json"));
    assert.ok(!exportedSdk.includes("sdk.test.mjs"));
    await assert.rejects(readdir(path.join(destination, "reai/lint")));
    await assert.rejects(readdir(path.join(destination, "packages")));
    assert.ok((await readdir(path.join(destination, "tools"))).includes("lint.mjs"));
    assert.ok((await readdir(path.join(destination, "tools"))).includes("sync-sdk.mjs"));
    assert.ok((await readdir(path.join(destination, "tools"))).includes("check-rendered.mjs"));
    assert.equal(pkg.scripts.lint, "node tools/lint.mjs");
    assert.equal(wrangler.build?.command, "node tools/lint.mjs");
    await assert.rejects(readdir(path.join(destination, "examples")));
    const styles = await readFile(
      path.join(destination, "public/styles.css"),
      "utf8",
    );
    assert.ok(styles.length > 0);
    await assert.rejects(exportStorefront("storefront", destination), {
      code: "EEXIST",
    });
    assert.equal(
      await readFile(path.join(destination, "public/styles.css"), "utf8"),
      styles,
    );
  } finally {
    await rm(parent, { recursive: true, force: true });
  }
});

test("exports static and app templates cleanly with preview workflow, lockfile, tests, and passing lint", async () => {
  const parent = await mkdtemp(path.join(os.tmpdir(), "reai-templates-"));
  const lintDir = path.resolve(import.meta.dirname, "../reai/lint");
  try {
    for (const template of TEMPLATE_NAMES) {
      const dest = path.join(parent, template);
      await exportStorefront(template, dest);
      const worker = await readFile(path.join(dest, "src/worker.js"), "utf8");
      assert.doesNotMatch(worker, /\.\.\/\.\.\/reai/);
      assert.ok((await readFile(path.join(dest, "package-lock.json"), "utf8")).includes('"wrangler"'));
      assert.ok((await readFile(path.join(dest, ".github/workflows/preview.yml"), "utf8")).length > 0);
      assert.ok((await readFile(path.join(dest, ".github/preview/preview.mjs"), "utf8")).length > 0);
      assert.ok((await readFile(path.join(dest, "tools/lint.mjs"), "utf8")).length > 0);
      assert.ok((await readFile(path.join(dest, "tools/sync-sdk.mjs"), "utf8")).length > 0);

      const testRun = spawnSync("node", ["--test", "src/worker.test.js"], {
        cwd: dest,
        encoding: "utf8",
      });
      assert.equal(testRun.status, 0, `${template} unit tests failed:\n${testRun.stdout}\n${testRun.stderr}`);

      const lintRun = spawnSync("go", ["-C", lintDir, "run", ".", "-dir", dest], {
        encoding: "utf8",
      });
      assert.equal(lintRun.status, 0, `${template} lint failed:\n${lintRun.stdout}\n${lintRun.stderr}`);
    }
  } finally {
    await rm(parent, { recursive: true, force: true });
  }
});
