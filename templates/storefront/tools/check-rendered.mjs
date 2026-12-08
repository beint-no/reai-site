#!/usr/bin/env node
/**
 * Offline Worker-rendered HTML verification for ReAI storefronts.
 *
 * Boots the built-in loopback mock Site API from `tools/dev.mjs`, invokes
 * `src/worker.js`'s `fetch()` across all primary storefront routes, asserts
 * HTTP status codes and security headers, dumps rendered HTML to a temp dir,
 * and runs `reai-site-lint -rendered-html <tmp>` so HTML, SEO, accessibility,
 * and JS-leak rules catch SSR template bugs at build time with zero credentials.
 */

import { spawnSync } from "node:child_process";
import { existsSync, mkdtempSync, readFileSync, rmSync, writeFileSync } from "node:fs";
import os from "node:os";
import path from "node:path";
import { startMockSiteApiServer } from "./dev.mjs";
import worker from "../src/worker.js";

const rootDir = path.resolve(import.meta.dirname, "..");
const publicDir = path.join(rootDir, "public");

const ROUTES = [
  { path: "/", file: "index.html", status: 200, html: true },
  { path: "/collections", file: "collections.html", status: 200, html: true },
  { path: "/collections/all", file: "collections-all.html", status: 200, html: true },
  { path: "/collections/nyheter", file: "collection-nyheter.html", status: 200, html: true },
  { path: "/products/nord-tur-termokopp", file: "product-detail.html", status: 200, html: true },
  { path: "/search?q=termokopp", file: "search.html", status: 200, html: true },
  { path: "/cart", file: "cart.html", status: 200, html: true },
  { path: "/pages/about", file: "page-about.html", status: 200, html: true },
  { path: "/pages/contact", file: "page-contact.html", status: 200, html: true },
  { path: "/pages/shipping", file: "page-shipping.html", status: 200, html: true },
  { path: "/pages/faq", file: "page-faq.html", status: 200, html: true },
  { path: "/policies/returns", file: "policy-returns.html", status: 200, html: true },
  { path: "/policies/privacy", file: "policy-privacy.html", status: 200, html: true },
  { path: "/policies/terms", file: "policy-terms.html", status: 200, html: true },
  { path: "/does-not-exist-404", file: "not-found.html", status: 404, html: true },
  { path: "/robots.txt", status: 200, html: false },
  { path: "/sitemap.xml", status: 200, html: false },
  { path: "/health", status: 200, html: false },
];

const assetsBinding = {
  /** @param {Request | string} input */
  async fetch(input) {
    const req = input instanceof Request ? input : new Request(input);
    const pathname = new URL(req.url).pathname.replace(/^\/+/, "");
    const abs = path.resolve(publicDir, pathname);
    if (!abs.startsWith(publicDir + path.sep) || !existsSync(abs)) {
      return new Response("Not Found", { status: 404 });
    }
    return new Response(readFileSync(abs), { status: 200 });
  },
};

const { server, baseUrl } = await startMockSiteApiServer();
const tmpDir = mkdtempSync(path.join(os.tmpdir(), "reai-rendered-html-"));

try {
  const env = {
    REAI_API_BASE_URL: baseUrl,
    REAI_SITE_CREDENTIAL: "local-mock-preview",
    ASSETS: assetsBinding,
  };
  /** @type {Promise<unknown>[]} */
  const pending = [];
  const ctx = {
    /** @param {Promise<unknown>} p */
    waitUntil(p) {
      pending.push(p);
    },
  };

  let htmlCount = 0;
  for (const route of ROUTES) {
    const res = await worker.fetch(new Request(`https://storefront.example.no${route.path}`), env, ctx);
    if (res.status !== route.status) {
      throw new Error(`Rendered check failed for ${route.path}: expected HTTP ${route.status}, got ${res.status}`);
    }
    if (!res.headers.get("content-security-policy") || res.headers.get("x-content-type-options") !== "nosniff") {
      throw new Error(`Rendered check failed for ${route.path}: missing baseline security headers`);
    }
    const body = await res.text();
    if (route.html && route.file) {
      writeFileSync(path.join(tmpDir, route.file), body, "utf8");
      htmlCount++;
    }
  }
  await Promise.allSettled(pending);

  const lint = spawnSync(
    process.execPath,
    [path.join(rootDir, "tools", "lint.mjs"), "-dir", rootDir, "-rendered-html", tmpDir],
    { cwd: rootDir, stdio: "inherit" },
  );
  if (lint.error) throw lint.error;
  if (lint.status !== 0) process.exit(lint.status ?? 1);
  process.stdout.write(`Verified ${ROUTES.length} Worker routes (${htmlCount} rendered HTML pages) offline.\n`);
} finally {
  rmSync(tmpDir, { recursive: true, force: true });
  await new Promise((resolve) => server.close(resolve));
}
