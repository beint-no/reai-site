#!/usr/bin/env node
/**
 * Out-of-the-box local development launcher for ReAI storefronts.
 *
 * - If `.dev.vars` exists with a real `REAI_SITE_CREDENTIAL`, runs `wrangler dev`
 *   directly against ReAI (`https://app.reai.no` or custom `REAI_API_BASE_URL`).
 * - Otherwise (or when `--mock` is passed), starts a zero-dependency local mock
 *   `/site/v1/*` server on an ephemeral loopback port and runs `wrangler dev`
 *   against it so local UI/route testing works immediately with zero credentials.
 *
 * Supports `PORT=8788 npm run dev` or `--port 8788` for parallel local previews.
 */

import { spawn } from "node:child_process";
import { existsSync, readFileSync } from "node:fs";
import http from "node:http";
import path from "node:path";
import { pathToFileURL } from "node:url";

const rootDir = path.resolve(import.meta.dirname, "..");
const rawArgs = process.argv.slice(2);
const forceMock = rawArgs.includes("--mock");
const passArgs = rawArgs.filter((a) => a !== "--mock");

const hasPortFlag = passArgs.some(
  (a) => a === "--port" || a === "-p" || a.startsWith("--port=") || a.startsWith("-p="),
);
if (!hasPortFlag && process.env.PORT) {
  passArgs.push("--port", process.env.PORT);
}

/** @returns {boolean} */
function hasConfiguredDevVars() {
  const devVarsPath = path.join(rootDir, ".dev.vars");
  if (!existsSync(devVarsPath)) return false;
  const text = readFileSync(devVarsPath, "utf8");
  for (const rawLine of text.split(/\r?\n/)) {
    const line = rawLine.trim();
    if (!line || line.startsWith("#")) continue;
    const eq = line.indexOf("=");
    if (eq < 0) continue;
    const key = line.slice(0, eq).trim();
    const val = line.slice(eq + 1).trim().replace(/^["']|["']$/g, "");
    if (key === "REAI_SITE_CREDENTIAL" && val && !val.startsWith("replace-with-")) {
      return true;
    }
  }
  return false;
}

const uuid = (n) => `10000000-0000-4000-8000-${String(n).padStart(12, "0")}`;

/** @param {string} locale */
function buildMockCatalog(locale) {
  const isEn = /^en(?:-|$)/i.test(locale);
  const products = [
    {
      id: uuid(1),
      handle: "nord-tur-termokopp",
      title: isEn ? "Nord Trail Thermal Mug" : "Nord Tur Termokopp",
      description: isEn
        ? "Leakproof stainless steel mug built for cold commutes and mountain trails."
        : "Lekkasjesikker termokopp i rustfritt stål for kalde morgener og turer.",
      brand: "Nord",
      productType: isEn ? "Drinkware" : "Drikkeflasker & kopper",
      images: [],
      variants: [
        {
          id: uuid(101),
          sku: "NORD-01-500",
          price: 349,
          compareAtPrice: 399,
          vatRate: 25,
          options: [{ name: isEn ? "Color" : "Farge", value: isEn ? "Forest Green" : "Skoggrønn" }],
        },
        {
          id: uuid(102),
          sku: "NORD-01-350",
          price: 299,
          compareAtPrice: null,
          vatRate: 25,
          options: [{ name: isEn ? "Color" : "Farge", value: isEn ? "Slate Blue" : "Skiferblå" }],
        },
      ],
    },
    {
      id: uuid(2),
      handle: "fjord-ullpledd",
      title: isEn ? "Fjord Merino Wool Throw" : "Fjord Merinoullpledd",
      description: isEn
        ? "Soft woven Norwegian merino wool throw for sofa and cabin evenings."
        : "Mykt vevd pledd i norsk merinoull til stue og hytte.",
      brand: "Fjord",
      productType: isEn ? "Home Textiles" : "Tekstil",
      images: [],
      variants: [
        {
          id: uuid(103),
          sku: "FJORD-01",
          price: 1290,
          compareAtPrice: null,
          vatRate: 25,
          options: [{ name: isEn ? "Size" : "Størrelse", value: "130 × 200 cm" }],
        },
      ],
    },
    {
      id: uuid(3),
      handle: "kyst-keramikk-krus",
      title: isEn ? "Kyst Stoneware Coffee Cup" : "Kyst Steintøy Kaffekopp",
      description: isEn
        ? "Hand-glazed matte stoneware cup fired in small batches."
        : "Håndglasert matt steintøykopp brent i små opplag.",
      brand: "Kyst",
      productType: isEn ? "Drinkware" : "Drikkeflasker & kopper",
      images: [],
      variants: [
        {
          id: uuid(104),
          sku: "KYST-01",
          price: 249,
          compareAtPrice: null,
          vatRate: 25,
          options: [{ name: isEn ? "Finish" : "Glasur", value: isEn ? "Sand" : "Sand" }],
        },
      ],
    },
    {
      id: uuid(4),
      handle: "vidda-dagstursekk",
      title: isEn ? "Vidda 22L Daypack" : "Vidda 22L Dagstursekk",
      description: isEn
        ? "Weather-resistant everyday backpack with padded laptop sleeve."
        : "Værbestandig hverdagssekk med polstret lomme for bærbar PC.",
      brand: "Nord",
      productType: isEn ? "Bags" : "Sekker",
      images: [],
      variants: [
        {
          id: uuid(105),
          sku: "VIDDA-22",
          price: 1490,
          compareAtPrice: 1690,
          vatRate: 25,
          options: [{ name: isEn ? "Volume" : "Volum", value: "22L" }],
        },
      ],
    },
  ];
  const collections = [
    {
      id: uuid(50),
      handle: "nyheter",
      title: isEn ? "New Arrivals" : "Nyheter",
      description: isEn ? "Freshly added local preview products." : "Utvalgte demoprodukter for lokal forhåndsvisning.",
      products: products.slice(0, 3).map((p) => ({ id: p.id })),
    },
    {
      id: uuid(51),
      handle: "tur-og-fritid",
      title: isEn ? "Outdoor & Travel" : "Tur og fritid",
      description: isEn ? "Gear built for everyday Nordic weather." : "Utstyr laget for nordisk vær.",
      products: [products[0], products[3]].map((p) => ({ id: p.id })),
    },
  ];
  return {
    catalogVersion: 1,
    marketId: uuid(9002),
    marketHandle: "default",
    locale: isEn ? "en" : "nb-NO",
    currency: "NOK",
    products,
    collections,
  };
}

/** @returns {Promise<{ server: http.Server, baseUrl: string }>} */
export function startMockSiteApiServer() {
  const site = {
    id: uuid(9001),
    name: "Local Preview Store",
    sourceLocale: "nb-NO",
    status: "enabled",
    markets: [
      {
        id: uuid(9002),
        name: "Norge",
        countries: ["NO"],
        handle: "default",
        locales: ["nb-NO", "en"],
        defaultLocale: "nb-NO",
        default: true,
        currency: "NOK",
      },
    ],
  };

  /** @param {http.ServerResponse} res @param {number} status @param {unknown} payload */
  const sendJson = (res, status, payload) => {
    const body = JSON.stringify(payload);
    res.writeHead(status, { "Content-Type": "application/json; charset=utf-8" });
    res.end(body);
  };

  const server = http.createServer((req, res) => {
    const url = new URL(req.url || "/", "http://127.0.0.1");
    const locale = url.searchParams.get("locale") || "nb-NO";
    const catalog = buildMockCatalog(locale);

    if (req.method === "GET" && url.pathname === "/site/v1/site") {
      return sendJson(res, 200, site);
    }
    if (
      req.method === "GET" &&
      (url.pathname === "/site/v1/commerce/storefront" ||
        url.pathname === "/site/v1/commerce/catalog")
    ) {
      return sendJson(res, 200, catalog);
    }
    if (req.method === "GET" && url.pathname.startsWith("/site/v1/commerce/products/")) {
      const handle = decodeURIComponent(url.pathname.slice("/site/v1/commerce/products/".length));
      const product = catalog.products.find((p) => p.handle === handle);
      return product
        ? sendJson(res, 200, { ...catalog, product })
        : sendJson(res, 404, { detail: "Product not found" });
    }
    if (req.method === "GET" && url.pathname === "/site/v1/commerce/collections") {
      return sendJson(res, 200, { ...catalog, collections: catalog.collections });
    }
    if (req.method === "GET" && url.pathname.startsWith("/site/v1/commerce/collections/")) {
      const handle = decodeURIComponent(url.pathname.slice("/site/v1/commerce/collections/".length));
      const collection = catalog.collections.find((c) => c.handle === handle);
      return collection
        ? sendJson(res, 200, { ...catalog, collection })
        : sendJson(res, 404, { detail: "Collection not found" });
    }
    if (req.method === "GET" && url.pathname.startsWith("/site/v1/commerce/availability")) {
      const repeated = url.searchParams.getAll("variantId").map((s) => s.trim()).filter(Boolean);
      const idsParam = url.searchParams.get("variantIds") || "";
      const single = url.pathname.slice("/site/v1/commerce/availability".length).replace(/^\//, "");
      const ids = single
        ? [decodeURIComponent(single)]
        : repeated.length > 0
          ? repeated
          : idsParam
              .split(",")
              .map((s) => s.trim())
              .filter(Boolean);
      const variants = ids.map((variantId) => ({ variantId, status: "AVAILABLE", quantity: 12 }));
      return sendJson(res, 200, single ? variants[0] : { variants });
    }
    if (req.method === "POST" && url.pathname === "/site/v1/commerce/cart-quote") {
      let body = "";
      req.on("data", (chunk) => { body += chunk; });
      req.on("end", () => {
        try {
          const parsed = JSON.parse(body || "{}");
          const variantIndex = new Map();
          for (const product of catalog.products) {
            for (const variant of product.variants) {
              variantIndex.set(variant.id, { product, variant });
            }
          }
          const requestedLines = Array.isArray(parsed.lines) ? parsed.lines : parsed.items || [];
          const lines = requestedLines
            .map((item) => {
              const found = variantIndex.get(item.variantId);
              if (!found) return null;
              const quantity = Math.max(1, Number(item.quantity) || 1);
              const option = item.subscriptionPlanId && found.variant.subscriptionPlans?.find((o) => o.id === item.subscriptionPlanId);
              if (item.subscriptionPlanId && !option) throw new Error("Unknown subscription plan");
              const unitPrice = option?.price ?? found.variant.price;
              const lineTotal = unitPrice * quantity;
              return {
                variantId: found.variant.id,
                productTitle: found.product.title,
                subscriptionPlanId: option?.id,
                subscriptionIntervalMonths: option?.intervalMonths,
                quantity,
                unitPrice,
                subtotal: lineTotal,
                total: lineTotal,
                lineTotal,
                available: true,
              };
            })
            .filter(Boolean);
          const subtotal = lines.reduce((sum, l) => sum + l.total, 0);
          sendJson(res, 200, { currency: "NOK", locale: "nb-NO", subtotal, total: subtotal, lines });
        } catch {
          sendJson(res, 400, { detail: "Invalid cart quote payload" });
        }
      });
      return;
    }
    if (req.method === "POST" && url.pathname === "/site/v1/commerce/checkout-sessions") {
      return sendJson(res, 503, {
        detail: "Checkout is disabled in offline mock mode. Connect .dev.vars to test live ReAI checkout.",
      });
    }
    if (req.method === "POST" && url.pathname === "/site/v1/analytics/events") {
      res.writeHead(204);
      res.end();
      return;
    }
    if (
      req.method === "POST" &&
      (url.pathname === "/site/v1/newsletter/subscriptions" ||
        url.pathname === "/site/v1/commerce/stock-subscriptions")
    ) {
      return sendJson(res, 200, { accepted: true });
    }
    return sendJson(res, 404, { detail: `Mock Site API route not found: ${url.pathname}` });
  });

  return new Promise((resolve, reject) => {
    server.once("error", reject);
    server.listen(0, "127.0.0.1", () => {
      const addr = server.address();
      if (!addr || typeof addr === "string") {
        reject(new Error("Could not determine mock server port"));
        return;
      }
      resolve({ server, baseUrl: `http://127.0.0.1:${addr.port}` });
    });
  });
}

const isDirectMain =
  Boolean(process.argv[1]) &&
  import.meta.url === pathToFileURL(path.resolve(process.argv[1])).href;

if (isDirectMain) {
  const useMock = forceMock || !hasConfiguredDevVars();
  /** @type {http.Server | null} */
  let mockServer = null;
  const wranglerArgs = ["dev", ...passArgs];

  if (useMock) {
    const started = await startMockSiteApiServer();
    mockServer = started.server;
    wranglerArgs.push(
      "--var",
      `REAI_API_BASE_URL:${started.baseUrl}`,
      "--var",
      "REAI_SITE_CREDENTIAL:local-mock-preview",
    );
    process.stderr.write(
      `\n[reai-dev] Using built-in local mock Site API (${started.baseUrl}) — zero credentials required.\n` +
        `[reai-dev] To preview live ReAI data instead, add a read-only PREVIEW REAI_SITE_CREDENTIAL to .dev.vars.\n\n`,
    );
  }

  const localWrangler = path.join(
    rootDir,
    "node_modules",
    ".bin",
    process.platform === "win32" ? "wrangler.cmd" : "wrangler",
  );
  const bin = existsSync(localWrangler) ? localWrangler : "npx";
  const cmdArgs = bin === "npx" ? ["wrangler", ...wranglerArgs] : wranglerArgs;

  const child = spawn(bin, cmdArgs, { cwd: rootDir, stdio: "inherit" });

  const shutdown = (signal) => {
    child.kill(signal);
  };
  process.on("SIGINT", () => shutdown("SIGINT"));
  process.on("SIGTERM", () => shutdown("SIGTERM"));

  child.on("exit", (code, signal) => {
    mockServer?.close();
    if (signal) {
      process.kill(process.pid, signal);
    } else {
      process.exit(code ?? 0);
    }
  });
}
