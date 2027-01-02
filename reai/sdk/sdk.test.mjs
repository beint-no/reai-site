import assert from "node:assert/strict";
import { createHmac } from "node:crypto";
import test from "node:test";

import {
  DEFAULT_PUBLIC_ASSET_CACHE,
  REVALIDATE_CACHE,
  REAI_ENV_BINDINGS,
  SPECULATION_RULES_PATH,
  ReaiPublicApiClient,
  ReaiPublicApiError,
  ReaiSiteClient,
  SDK_PACKAGE,
  SDK_VERSION,
  applySecurityHeaders,
  assertSafeCheckoutUrl,
  buildBreadcrumbJsonLd,
  buildEarlyHintsLink,
  buildOrganizationJsonLd,
  buildProductJsonLd,
  buildSitemapIndexXml,
  buildSitemapXml,
  clear,
  createIsolatedSiteCache,
  createPublicApiClientFromEnv,
  createReaiClients,
  createSiteApiClientFromEnv,
  createStaticSiteWorker,
  createStorefrontAnalytics,
  createStorefrontLoader,
  deriveCacheScope,
  el,
  escapeHtml,
  escapeJsonLd,
  shareImageUrl,
  extractAttribution,
  finalizeResponse,
  handleAnalyticsIngest,
  handleCanonicalRedirect,
  handlePublicAssetRoutes,
  handleSpeculationRulesRoute,
  handleWorkersDevRobots,
  html,
  htmlResponse,
  isCheckoutEnabled,
  isSameOriginRequest,
  jsonResponse,
  loadVariantAvailability,
  mount,
  normalizePathPrefix,
  parseCheckoutLines,
  parseListHandles,
  parseSubscribeBody,
  rawHtml,
  readBoundedJson,
  renderJsonLdScript,
  resolveReaiApiBaseUrl,
  sanitizeAnalyticsBatch,
  searchCatalog,
  searchItems,
  selectDestination,
  selectMarket,
  stripPathPrefix,
  timingSafeEqual,
  tokenizeSearchQuery,
  unwrapSiteDelivery,
  validateNewsletterPayload,
  validateStockSubscribePayload,
  validateSubscribeIdentity,
  verifyTurnstileToken,
  verifyWebhookHmac,
  withAssetHeaders,
  withHsts,
  withLinkPrefetch,
} from "./index.mjs";

test("SDK exports package metadata", () => {
  assert.equal(SDK_PACKAGE, "@reai/site-sdk");
  assert.match(SDK_VERSION, /^\d+\.\d+\.\d+$/);
});

test("ReaiPublicApiClient sends Bearer auth, query params, Idempotency-Key, retries safe 503, and rejects non-/api paths", async () => {
  /** @type {Array<{ url: string, init: RequestInit }>} */
  const calls = [];
  let attempt = 0;
  /** @type {typeof fetch} */
  const fakeFetch = async (input, init = {}) => {
    calls.push({ url: String(input), init });
    attempt++;
    if (attempt === 1) {
      return new Response("upstream busy", { status: 503 });
    }
    return new Response(JSON.stringify({ items: [{ id: "sub-1" }] }), {
      status: 200,
      headers: { "Content-Type": "application/json" },
    });
  };

  const client = new ReaiPublicApiClient({
    token: "secret-bearer-token",
    baseUrl: "https://app.reai.no/",
    fetch: fakeFetch,
  });

  const data = await client.get("/api/subscriptions", {
    query: { status: "ACTIVE", limit: 20, skip: undefined },
  });
  assert.deepEqual(data, { items: [{ id: "sub-1" }] });
  assert.equal(calls.length, 2, "GET should retry once on 503");
  assert.equal(calls[0]?.url, "https://app.reai.no/api/subscriptions?status=ACTIVE&limit=20");
  const authHeader = new Headers(calls[0]?.init.headers).get("Authorization");
  assert.equal(authHeader, "Bearer secret-bearer-token");

  await assert.rejects(
    () => client.get("/site/v1/site"),
    /only targets ReAI Public API/,
  );
  await assert.rejects(
    () => client.get("https://evil.example/api/customers"),
    /requires a relative/,
  );

  const errClient = new ReaiPublicApiClient({
    token: "tok",
    fetch: async () => new Response(JSON.stringify({ error: "not_found" }), {
      status: 404,
      headers: { "Content-Type": "application/json", "X-Request-Id": "req-42" },
    }),
  });
  await assert.rejects(
    () => errClient.post("/api/customers", { name: "Ada" }, { idempotencyKey: "idem-1" }),
    (err) => err instanceof ReaiPublicApiError && err.status === 404 && err.requestId === "req-42",
  );
});

test("verifyWebhookHmac validates SHA-256 signatures in constant time", async () => {
  const payload = JSON.stringify({ event: "subscription.renewed", id: "sub_123" });
  const secret = "whsec_test_secret_key";
  const goodHex = createHmac("sha256", secret).update(payload).digest("hex");

  assert.equal(await verifyWebhookHmac({ payload, secret, signatureHex: goodHex }), true);
  assert.equal(await verifyWebhookHmac({ payload, secret, signatureHex: `sha256=${goodHex.toUpperCase()}` }), true);
  assert.equal(await verifyWebhookHmac({ payload: `${payload} `, secret, signatureHex: goodHex }), false);
  assert.equal(await verifyWebhookHmac({ payload, secret, signatureHex: "not-hex" }), false);
});

test("createIsolatedSiteCache isolates stores by credential/origin, supports ETag 304, and refuses availability keys", async () => {
  /** @type {Map<string, Response>} */
  const backing = new Map();
  const fakeCache = /** @type {Cache} */ (/** @type {unknown} */ ({
    async match(req) {
      const hit = backing.get(req.url);
      return hit ? hit.clone() : undefined;
    },
    async put(req, res) {
      backing.set(req.url, res.clone());
    },
  }));

  const scopeA = await deriveCacheScope({
    origin: "https://a.respiro.workers.dev",
    apiBaseUrl: "https://app.reai.no",
    credential: "cred-a",
  });
  const scopeB = await deriveCacheScope({
    origin: "https://b.respiro.workers.dev",
    apiBaseUrl: "https://app.reai.no",
    credential: "cred-b",
  });
  assert.notEqual(scopeA, scopeB);
  assert.equal(scopeA.length, 64);

  const cacheA = createIsolatedSiteCache({
    origin: "https://a.respiro.workers.dev",
    apiBaseUrl: "https://app.reai.no",
    credential: "cred-a",
    cache: fakeCache,
    freshSeconds: 0,
  });
  const cacheB = createIsolatedSiteCache({
    origin: "https://b.respiro.workers.dev",
    apiBaseUrl: "https://app.reai.no",
    credential: "cred-b",
    cache: fakeCache,
    freshSeconds: 60,
  });

  const a1 = await cacheA.getOrFetch("site", async () => ({ status: 200, data: { store: "A" }, etag: '"e1"' }));
  const b1 = await cacheB.getOrFetch("site", async () => ({ status: 200, data: { store: "B" }, etag: '"e2"' }));
  assert.deepEqual(a1, { store: "A" });
  assert.deepEqual(b1, { store: "B" });

  let sawEtag = null;
  const a2 = await cacheA.getOrFetch("site", async (etag) => {
    sawEtag = etag;
    return { status: 304, etag: '"e1"' };
  });
  assert.equal(sawEtag, '"e1"');
  assert.deepEqual(a2, { store: "A" });

  await assert.rejects(
    () => cacheA.getOrFetch("availabilities/no", async () => ({ status: 200, data: {} })),
    /Refusing to cache live availability/,
  );
});

test("worker-security applies HSTS, baseline CSP, workers.dev noindex, canonical redirect, and preview robots.txt", async () => {
  const previewUrl = new URL("https://demo.respiro.workers.dev/products");
  const headers = applySecurityHeaders(new Headers(), { url: previewUrl });
  assert.ok(headers.get("Strict-Transport-Security"));
  assert.ok(headers.get("Content-Security-Policy"));
  assert.equal(headers.get("X-Content-Type-Options"), "nosniff");
  assert.equal(headers.get("X-Robots-Tag"), "noindex, nofollow");

  const redir = handleCanonicalRedirect(new Request("https://www.example.no/shop?sort=price"), { canonicalHost: "example.no" });
  assert.equal(redir?.status, 301);
  assert.equal(redir?.headers.get("Location"), "https://example.no/shop?sort=price");
  assert.equal(handleCanonicalRedirect(new Request("https://example.no/shop"), { canonicalHost: "example.no" }), null);

  const robots = handleWorkersDevRobots(new Request("https://demo.respiro.workers.dev/robots.txt"));
  assert.equal(robots?.status, 200);
  assert.equal(robots?.headers.get("X-Robots-Tag"), "noindex, nofollow");
  assert.match(await robots.text(), /Disallow: \//);
  assert.equal(handleWorkersDevRobots(new Request("https://example.no/robots.txt")), null);
});

test("worker-checkout enforces disabled flag, same-origin CSRF, and checkoutUrl origin validation", () => {
  assert.equal(isCheckoutEnabled({ CHECKOUT_ENABLED: "false" }), false);
  assert.equal(isCheckoutEnabled({ STOREFRONT_CHECKOUT_ENABLED: "false" }), false);
  assert.equal(isCheckoutEnabled({ CHECKOUT_ENABLED: "true" }), true);

  assert.equal(
    isSameOriginRequest(new Request("https://shop.no/reai/checkout", { method: "POST", headers: { Origin: "https://shop.no" } })),
    true,
  );
  assert.equal(
    isSameOriginRequest(new Request("https://shop.no/reai/checkout", { method: "POST", headers: { Origin: "https://evil.example" } })),
    false,
  );

  assert.equal(
    assertSafeCheckoutUrl("https://app.reai.no/checkout/abc", "https://app.reai.no"),
    "https://app.reai.no/checkout/abc",
  );
  assert.throws(
    () => assertSafeCheckoutUrl("https://phishing.example/checkout/abc", "https://app.reai.no"),
    /Unexpected checkout destination origin/,
  );
});

test("verifyTurnstileToken fails closed on missing input, network error, or mismatch and succeeds on valid match", async () => {
  assert.equal((await verifyTurnstileToken({ token: "", secret: "s" })).ok, false);
  assert.equal((await verifyTurnstileToken({ token: "t", secret: "" })).ok, false);

  const okRes = await verifyTurnstileToken({
    token: "tok",
    secret: "sec",
    expectedAction: "newsletter",
    expectedHostname: "shop.no",
    fetch: async () => new Response(JSON.stringify({ success: true, action: "newsletter", hostname: "shop.no" }), { status: 200 }),
  });
  assert.equal(okRes.ok, true);

  const mismatch = await verifyTurnstileToken({
    token: "tok",
    secret: "sec",
    expectedAction: "newsletter",
    fetch: async () => new Response(JSON.stringify({ success: true, action: "other" }), { status: 200 }),
  });
  assert.equal(mismatch.ok, false);
  assert.deepEqual(mismatch.errorCodes, ["action-mismatch"]);
});

test("handleAnalyticsIngest suppresses *.workers.dev with 204 and forwards valid same-origin batches", async () => {
  let forwarded = null;
  const previewRes = await handleAnalyticsIngest(
    new Request("https://demo.respiro.workers.dev/reai/analytics", {
      method: "POST",
      headers: { Origin: "https://demo.respiro.workers.dev" },
      body: JSON.stringify({ events: [{ kind: "page_view" }] }),
    }),
    { forward: async (p) => { forwarded = p; } },
  );
  assert.equal(previewRes.status, 204);
  assert.equal(previewRes.headers.get("Cache-Control"), "no-store");
  assert.equal(forwarded, null);

  const prodRes = await handleAnalyticsIngest(
    new Request("https://shop.no/reai/analytics", {
      method: "POST",
      headers: { Origin: "https://shop.no" },
      body: JSON.stringify({ events: [{ kind: "page_view" }] }),
    }),
    { forward: async (p) => { forwarded = p; } },
  );
  assert.equal(prodRes.status, 204);
  assert.deepEqual(forwarded, { events: [{ kind: "page_view" }] });
});

test("createStorefrontAnalytics respects GPC/DNT/preview hosts, captures UTMs + referrerHost, and flushes checkoutAnalytics", async () => {
  /** @type {Array<Record<string, unknown>>} */
  const sent = [];
  const storeMap = new Map();
  const analytics = createStorefrontAnalytics({
    endpoint: "/reai/analytics/events",
    flushDelayMs: 60_000,
    fetch: async (_url, init) => {
      sent.push(JSON.parse(String(init?.body)));
      return new Response(null, { status: 204 });
    },
    getLocation: () => ({
      href: "https://shop.no/products/coat?utm_source=instagram&utm_campaign=winter&utm_id=21489123456",
      hostname: "shop.no",
      pathname: "/products/coat",
    }),
    getNavigator: () => ({ onLine: true, globalPrivacyControl: false, doNotTrack: null }),
    getDocument: () => ({ readyState: "complete", visibilityState: "visible", referrer: "https://google.com/search" }),
    getStorage: () => ({
      getItem: (k) => storeMap.get(k) ?? null,
      setItem: (k, v) => { storeMap.set(k, v); },
    }),
  });

  const eventId = analytics.track("page_view");
  assert.ok(eventId);
  const checkoutPayload = await analytics.checkoutAnalytics();
  assert.ok(checkoutPayload.analyticsSessionId);
  assert.equal(sent.length, 1);
  const firstEvent = /** @type {any} */ (sent[0]).events[0];
  assert.equal(firstEvent.utmSource, "instagram");
  assert.equal(firstEvent.utmCampaign, "winter");
  assert.equal(firstEvent.utmId, "21489123456");
  assert.equal(firstEvent.referrerHost, "google.com");

  // Preview host & GPC must disable tracking completely.
  const previewAnalytics = createStorefrontAnalytics({
    getLocation: () => ({ href: "https://demo.respiro.workers.dev/", hostname: "demo.respiro.workers.dev", pathname: "/" }),
    getNavigator: () => ({ onLine: true }),
    getDocument: () => ({}),
    getStorage: () => null,
  });
  assert.equal(previewAnalytics.isEnabled(), false);
  assert.equal(previewAnalytics.track("page_view"), undefined);
});

test("ReaiPublicApiClient enforces redirect: manual, X-Tenant-Id header, paginate(), and createPublicApiClientFromEnv", async () => {
  /** @type {Array<{ url: string, redirect: string | undefined, tenant: string | null }>} */
  const seen = [];
  const client = createPublicApiClientFromEnv(
    { REAI_API_TOKEN: "tok-tenant", REAI_TENANT_ID: "2837" },
    {
      fetch: async (input, init = {}) => {
        const u = new URL(String(input));
        seen.push({
          url: u.pathname + u.search,
          redirect: init.redirect,
          tenant: new Headers(init.headers).get("X-Tenant-Id"),
        });
        const page = Number(u.searchParams.get("page") || "1");
        if (page === 1) {
          return new Response(JSON.stringify({ items: [{ id: 1 }, { id: 2 }], hasNext: true, totalItems: 3 }), {
            status: 200,
            headers: { "Content-Type": "application/json" },
          });
        }
        return new Response(JSON.stringify({ items: [{ id: 3 }], hasNext: false, totalItems: 3 }), {
          status: 200,
          headers: { "Content-Type": "application/json" },
        });
      },
    },
  );

  const collected = [];
  for await (const item of client.paginate("/api/subscriptions", { pageSize: 2, query: { active: true } })) {
    collected.push(item);
  }
  assert.deepEqual(collected, [{ id: 1 }, { id: 2 }, { id: 3 }]);
  assert.equal(seen.length, 2);
  assert.equal(seen[0]?.redirect, "manual");
  assert.equal(seen[0]?.tenant, "2837");
});

test("worker-html and worker-response escape XSS/JSON-LD, build XML sitemaps, and enforce headers", async () => {
  assert.equal(escapeHtml(`<a href="x">'&'</a>`), "&lt;a href=&quot;x&quot;&gt;&#39;&amp;&#39;&lt;/a&gt;");
  assert.equal(
    html`<p>${"<script>x</script>"}${false}${null}${[rawHtml("<b>ok</b>"), "&"]}</p>`,
    "<p>&lt;script&gt;x&lt;/script&gt;<b>ok</b>&amp;</p>",
  );
  const ld = escapeJsonLd({ name: "</script><script>alert(1)</script>" });
  assert.ok(!ld.includes("</script>"), "escapeJsonLd must neutralize closing script tags");

  const xml = buildSitemapXml([
    { loc: "https://shop.no/", lastmod: "2026-12-01" },
    "https://shop.no/products/a&b",
    "http://insecure.example/skip",
  ]);
  assert.match(xml, /<loc>https:\/\/shop\.no\/<\/loc><lastmod>2026-12-01<\/lastmod>/);
  assert.match(xml, /<loc>https:\/\/shop\.no\/products\/a&amp;b<\/loc>/);
  assert.ok(!xml.includes("insecure.example"));

  const url = new URL("https://demo.respiro.workers.dev/products");
  const htmlRes = htmlResponse("<h1>Hi</h1>", { url, status: 404 });
  assert.equal(htmlRes.status, 404);
  assert.equal(htmlRes.headers.get("Cache-Control"), "no-store");
  assert.equal(htmlRes.headers.get("X-Robots-Tag"), "noindex, nofollow");

  const jsonRes = jsonResponse({ ok: true }, { url });
  assert.equal(jsonRes.headers.get("Content-Type"), "application/json; charset=utf-8");
  assert.equal(jsonRes.headers.get("Cache-Control"), "no-store");

  const assetRes = withAssetHeaders(
    new Response("body{}", { status: 200, headers: { "Content-Type": "text/css" } }),
    new Request("https://shop.no/styles.css"),
  );
  assert.equal(assetRes.headers.get("Cache-Control"), REVALIDATE_CACHE);
  assert.equal(assetRes.headers.get("X-Content-Type-Options"), "nosniff");
  const imageRes = withAssetHeaders(new Response("PNG"), new Request("https://shop.no/logo.png"));
  assert.match(imageRes.headers.get("Cache-Control") || "", /max-age=3600/);
});

test("createStaticSiteWorker handles www redirect, workers.dev robots, security headers, caching, and beforeRequest", async () => {
  const worker = createStaticSiteWorker({
    canonicalHost: "example.no",
    beforeRequest: ({ url }) => (url.pathname === "/ping" ? new Response("pong") : null),
  });
  const env = {
    ASSETS: {
      fetch: async (req) => {
        const p = new URL(req.url).pathname;
        if (p === "/missing") return new Response("Not Found", { status: 404 });
        return new Response("ok", { status: 200 });
      },
    },
  };

  const redir = await worker.fetch(new Request("https://www.example.no/menu?a=1"), env, {});
  assert.equal(redir.status, 301);
  assert.equal(redir.headers.get("Location"), "https://example.no/menu?a=1");
  assert.match(redir.headers.get("Strict-Transport-Security") || "", /max-age=31536000/);

  const robots = await worker.fetch(new Request("https://preview.respiro.workers.dev/robots.txt"), env, {});
  assert.equal(robots.status, 200);
  assert.match(await robots.text(), /Disallow: \//);
  assert.equal(robots.headers.get("X-Robots-Tag"), "noindex, nofollow");

  const page = await worker.fetch(new Request("https://example.no/"), env, {});
  assert.equal(page.status, 200);
  assert.equal(page.headers.get("Cache-Control"), REVALIDATE_CACHE);
  assert.ok(page.headers.get("Content-Security-Policy"));
  assert.equal(page.headers.get("X-Content-Type-Options"), "nosniff");

  const asset = await worker.fetch(new Request("https://example.no/hero.avif"), env, {});
  assert.match(asset.headers.get("Cache-Control") || "", /max-age=3600/);
  for (const file of ["styles.css", "app.js", "app.mjs"]) {
    const code = await worker.fetch(new Request(`https://example.no/${file}?v=1`), env, {});
    assert.equal(code.headers.get("Cache-Control"), REVALIDATE_CACHE);
  }

  const notFound = await worker.fetch(new Request("https://example.no/missing"), env, {});
  assert.equal(notFound.status, 404);
  assert.equal(notFound.headers.get("Cache-Control"), "no-store");

  const hook = await worker.fetch(new Request("https://example.no/ping"), env, {});
  assert.equal(await hook.text(), "pong");
  assert.match(hook.headers.get("Strict-Transport-Security") || "", /max-age=31536000/);
  assert.equal(hook.headers.get("X-Content-Type-Options"), "nosniff");
  assert.equal(hook.headers.get("Referrer-Policy"), "strict-origin-when-cross-origin");
  assert.ok(hook.headers.get("Content-Security-Policy"));
});

test("finalizeResponse preserves custom headers while enforcing HSTS, baseline security headers, and workers.dev noindex", async () => {
  const asset = new Response("body{}", {
    status: 200,
    headers: {
      "Content-Type": "text/css; charset=utf-8",
      "Referrer-Policy": "same-origin",
      "X-Robots-Tag": "index, follow",
    },
  });
  const finalized = finalizeResponse(asset, "https://preview.respiro.workers.dev/style.css", {
    frameOptions: "DENY",
    applyDefaultCsp: true,
  });
  assert.equal(finalized.status, 200);
  assert.equal(await finalized.text(), "body{}");
  assert.equal(finalized.headers.get("Content-Type"), "text/css; charset=utf-8");
  assert.equal(finalized.headers.get("Referrer-Policy"), "same-origin", "preserves existing header by default");
  assert.equal(finalized.headers.get("X-Content-Type-Options"), "nosniff");
  assert.equal(finalized.headers.get("X-Frame-Options"), "DENY");
  assert.ok(finalized.headers.get("Content-Security-Policy"));
  assert.match(finalized.headers.get("Strict-Transport-Security") || "", /max-age=31536000/);
  assert.equal(
    finalized.headers.get("X-Robots-Tag"),
    "noindex, nofollow",
    "always overrides X-Robots-Tag on *.workers.dev",
  );
});

test("createReaiClients wires Site API and opt-in Public API from canonical env bindings with safe fallback keys", async () => {
  assert.deepEqual(REAI_ENV_BINDINGS, {
    apiBaseUrl: "REAI_API_BASE_URL",
    siteCredential: "REAI_SITE_CREDENTIAL",
    publicApiToken: "REAI_API_TOKEN",
    tenantId: "REAI_TENANT_ID",
  });
  assert.equal(resolveReaiApiBaseUrl({ REAI_API_BASE_URL: "https://app.reai.no/" }), "https://app.reai.no");
  assert.throws(() => resolveReaiApiBaseUrl({ REAI_API_BASE_URL: "http://example.com" }), /https:\/\//);

  // Storefront-only Worker (no Public API token)
  const storefrontOnly = createReaiClients({
    REAI_API_BASE_URL: "https://app.reai.no",
    REAI_SITE_CREDENTIAL: "reai_site_demo",
  });
  assert.equal(storefrontOnly.hasSiteApi, true);
  assert.equal(storefrontOnly.hasPublicApi, false);
  assert.equal(storefrontOnly.publicApi, null);
  assert.ok(storefrontOnly.site);

  // Optional factory returns null cleanly
  assert.equal(createPublicApiClientFromEnv({}, { optional: true }), null);
  assert.equal(createSiteApiClientFromEnv({}, { optional: true }), null);

  // Dual-API Worker with fallback legacy secret key bridge
  /** @type {string[]} */
  const seenAuth = [];
  const dual = createReaiClients(
    {
      REAI_API_BASE_URL: "https://app.reai.no",
      REAI_SITE_CREDENTIAL: "reai_site_demo",
      SWAY_BILLING_READ: "legacy-public-token",
    },
    {
      fallbackPublicApiTokenKeys: ["SWAY_BILLING_READ"],
      fetch: async (_url, init = {}) => {
        seenAuth.push(new Headers(init.headers).get("Authorization") || "");
        return new Response(JSON.stringify({ items: [] }), {
          status: 200,
          headers: { "Content-Type": "application/json" },
        });
      },
    },
  );
  assert.equal(dual.hasSiteApi, true);
  assert.equal(dual.hasPublicApi, true);
  assert.ok(dual.publicApi);
  await dual.publicApi.get("/api/invoices");
  assert.deepEqual(seenAuth, ["Bearer legacy-public-token"]);
});

test("handlePublicAssetRoutes serves allowlisted paths & aliases with security headers and 24h Cache-Control", async () => {
  /** @type {string[]} */
  const fetched = [];
  const env = {
    ASSETS: {
      /** @param {Request | string} input */
      async fetch(input) {
        const req = input instanceof Request ? input : new Request(input);
        const u = new URL(req.url);
        fetched.push(`${req.method} ${u.pathname}`);
        if (u.pathname === "/assets/img/email-logo.png") {
          return new Response("PNG", { status: 200, headers: { "Content-Type": "image/png" } });
        }
        return new Response("Not Found", { status: 404 });
      },
    },
  };

  // Alias map (e.g. /lopeklar-epostlogo.png -> /assets/img/email-logo.png)
  const hit = await handlePublicAssetRoutes(
    new Request("https://lopeklar.no/lopeklar-epostlogo.png?v=1"),
    env,
    { "/lopeklar-epostlogo.png": "/assets/img/email-logo.png" },
  );
  assert.ok(hit);
  assert.equal(hit.status, 200);
  assert.equal(await hit.text(), "PNG");
  assert.equal(hit.headers.get("Cache-Control"), DEFAULT_PUBLIC_ASSET_CACHE);
  assert.equal(hit.headers.get("X-Content-Type-Options"), "nosniff");
  assert.ok(hit.headers.get("Strict-Transport-Security"));
  assert.equal(fetched[0], "GET /assets/img/email-logo.png");

  // CSS and JavaScript always revalidate, and an unchanged file is not sent again
  const unchanged = await handlePublicAssetRoutes(
    new Request("https://shop.no/styles.css", { headers: { "If-None-Match": '"v1"' } }),
    { ASSETS: { async fetch(input) {
      const etag = new Request(input).headers.get("If-None-Match");
      return new Response(null, { status: etag === '"v1"' ? 304 : 500 });
    } } },
    ["/styles.css"],
  );
  assert.equal(unchanged?.status, 304);
  assert.equal(unchanged?.headers.get("Cache-Control"), REVALIDATE_CACHE);

  // Non-matching path returns null so gate/router runs
  const miss = await handlePublicAssetRoutes(
    new Request("https://lopeklar.no/private"),
    env,
    { "/lopeklar-epostlogo.png": "/assets/img/email-logo.png" },
  );
  assert.equal(miss, null);

  // POST returns null
  const postMiss = await handlePublicAssetRoutes(
    new Request("https://lopeklar.no/lopeklar-epostlogo.png", { method: "POST" }),
    env,
    { "/lopeklar-epostlogo.png": "/assets/img/email-logo.png" },
  );
  assert.equal(postMiss, null);

  // Array form + workers.dev noindex + 404 no-store
  const missingOnDisk = await handlePublicAssetRoutes(
    new Request("https://demo.respiro.workers.dev/missing.png", { method: "HEAD" }),
    env,
    ["/missing.png"],
  );
  assert.ok(missingOnDisk);
  assert.equal(missingOnDisk.status, 404);
  assert.equal(missingOnDisk.headers.get("Cache-Control"), "no-store");
  assert.equal(missingOnDisk.headers.get("X-Robots-Tag"), "noindex, nofollow");
});

test("browser-dom el(), mount(), and clear() build safe DOM trees without innerHTML and reject javascript: URLs", () => {
  const prevDoc = globalThis.document;
  /** @param {string} tag */
  const makeNode = (tag) => {
    /** @type {any} */
    const node = {
      tagName: tag.toUpperCase(),
      className: "",
      dataset: {},
      style: {},
      /** @type {Record<string, string>} */
      attrs: {},
      /** @type {any[]} */
      children: [],
      /** @type {Record<string, Function[]>} */
      listeners: {},
      /** @param {string} k @param {string} v */
      setAttribute(k, v) { this.attrs[k] = v; },
      /** @param {any} c */
      appendChild(c) {
        if (c.isFragment) this.children.push(...c.children);
        else this.children.push(c);
        return c;
      },
      /** @param {...any} items */
      replaceChildren(...items) {
        this.children = [];
        for (const item of items) this.appendChild(item);
      },
      /** @param {string} ev @param {Function} fn */
      addEventListener(ev, fn) {
        (this.listeners[ev] ||= []).push(fn);
      },
    };
    return node;
  };
  /** @type {any} */ (globalThis).document = {
    createElement: makeNode,
    /** @param {string} text */
    createTextNode: (text) => ({ nodeType: 3, textContent: text }),
    createDocumentFragment: () => ({
      isFragment: true,
      /** @type {any[]} */
      children: [],
      /** @param {any} c */
      appendChild(c) { this.children.push(c); return c; },
    }),
  };
  try {
    let clicked = 0;
    const btn = el(
      "button",
      {
        type: "button",
        class: "cta",
        disabled: false,
        hidden: true,
        dataset: { id: "42" },
        onClick: () => { clicked++; },
      },
      "Buy <script>alert(1)</script>",
    );
    assert.equal(btn.tagName, "BUTTON");
    assert.equal(btn.className, "cta");
    assert.equal(btn.attrs["type"], "button");
    assert.equal(btn.attrs["hidden"], "");
    assert.equal("disabled" in btn.attrs, false);
    assert.equal(btn.dataset.id, "42");
    assert.equal(btn.children[0].nodeType, 3);
    assert.equal(btn.children[0].textContent, "Buy <script>alert(1)</script>");
    btn.listeners["click"][0]();
    assert.equal(clicked, 1);

    assert.throws(() => el("a", { href: "javascript:alert(1)" }, "bad"), /unsafe URL/);

    const container = makeNode("div");
    mount(container, btn, "tail");
    assert.equal(container.children.length, 2);
    clear(container);
    assert.equal(container.children.length, 0);
  } finally {
    /** @type {any} */ (globalThis).document = prevDoc;
  }
});

test("searchItems and searchCatalog support exact SKU, Nordic folding, compound words, and typo tolerance", () => {
  assert.deepEqual(tokenizeSearchQuery("  Blå   termokopp!!  blå "), ["blå", "termokopp"]);

  const products = [
    {
      id: "p1",
      title: "Nord Tur Termokopp",
      handle: "nord-tur",
      brand: "Nord",
      description: "Lekkasjesikker 500 ml flaske for tur.",
      variants: [
        { sku: "NORD-02", options: [{ name: "Farge", value: "Blå" }] },
        { sku: "NORD-03", options: [{ name: "Farge", value: "Grønn" }] },
      ],
    },
    {
      id: "p2",
      title: "Sørland Ølglass",
      handle: "sorland-olglass",
      brand: "Kyst",
      description: "Klassisk glass til drikke.",
      variants: [{ sku: "KYST-01", options: [{ name: "Størrelse", value: "400 ml" }] }],
    },
  ];
  const collections = [{ title: "Friluftsliv", handle: "friluft", products: [{ id: "p1" }] }];

  // Exact SKU ranks first
  const skuHit = searchCatalog(products, "NORD-02", { collections });
  assert.equal(skuHit.total, 1);
  assert.equal(skuHit.items[0]?.id, "p1");

  // Nordic ASCII folding ("bla" -> "blå", "olglass" -> "ølglass", "sorland" -> "sørland")
  assert.equal(searchCatalog(products, "bla nord", { collections }).items[0]?.id, "p1");
  assert.equal(searchCatalog(products, "sorland olglass", { collections }).items[0]?.id, "p2");

  // Compound word & collection matching
  assert.equal(searchCatalog(products, "termo kopp friluft", { collections }).items[0]?.id, "p1");

  // Single-edit typo tolerance (transposition / missing middle letter)
  assert.equal(searchCatalog(products, "temrokopp", { collections }).items[0]?.id, "p1");
  assert.equal(searchCatalog(products, "temrokopp", { collections, typoTolerance: false }).total, 0);

  // Generic searchItems for non-commerce pages/libraries (prefix + 1-edit typo)
  const docs = [
    { name: "Vev", text: "Compile-time SQL generator for PostgreSQL 19" },
    { name: "Thim", text: "Static HTML template compiler for Kotlin" },
  ];
  const docHit = searchItems(docs, "postgreql", {
    fields: (d) => [
      { text: d.name, weight: 8 },
      { text: d.text, weight: 2 },
    ],
  });
  assert.equal(docHit.total, 1);
  assert.equal(docHit.items[0]?.name, "Vev");
});

test("storefront worker helpers validate JSON/checkout/analytics, load availability in batches, and cache storefronts safely", async () => {
  const validId = "10000000-0000-4000-8000-000000000001";
  const sessionId = "10000000-0000-4000-8000-000000000002";

  // readBoundedJson
  assert.deepEqual(
    await readBoundedJson(new Request("https://shop.no/", { method: "POST", body: JSON.stringify({ ok: 1 }) }), 64),
    { ok: 1 },
  );
  assert.equal(
    await readBoundedJson(new Request("https://shop.no/", { method: "POST", body: "x".repeat(100) }), 16),
    null,
  );
  assert.equal(
    await readBoundedJson(new Request("https://shop.no/", { method: "POST", body: "{invalid" }), 64),
    null,
  );

  // parseCheckoutLines
  assert.deepEqual(parseCheckoutLines({ lines: [{ variantId: validId, quantity: 2 }] }), [
    { variantId: validId, quantity: 2 },
  ]);
  assert.equal(parseCheckoutLines({ lines: [] }), null);
  assert.equal(parseCheckoutLines({ lines: [{ variantId: "bad", quantity: 1 }] }), null);
  assert.equal(parseCheckoutLines({ lines: [{ variantId: validId, quantity: 99 }] }), null);

  // extractAttribution & sanitizeAnalyticsBatch
  assert.deepEqual(extractAttribution({ utmSource: " google ", utmCampaign: "", utmId: " 21489123456 ", referrerHost: "example.no" }), {
    utmSource: "google",
    utmId: "21489123456",
    referrerHost: "example.no",
  });
  const sanitized = sanitizeAnalyticsBatch({
    events: [
      {
        id: validId,
        sessionId,
        kind: "page_view",
        path: "/products/mug",
        utmSource: "newsletter",
        quantity: 2,
      },
    ],
    emailVisitTracking: true,
  });
  assert.equal(sanitized?.events.length, 1);
  assert.equal(sanitized?.emailVisitTracking, true);
  assert.equal(sanitizeAnalyticsBatch({ events: [{ id: validId, sessionId, kind: "page_view", path: "/bad?q=1" }] }), null);

  // loadVariantAvailability + unwrapSiteDelivery
  const products = [{ variants: [{ id: validId, outOfStock: false }] }];
  const avail = await loadVariantAvailability(
    {
      async availabilities(ids) {
        return {
          response: new Response(JSON.stringify({ variants: ids.map((id) => ({ variantId: id, status: "OUT_OF_STOCK" })) }), {
            status: 200,
            headers: { "Content-Type": "application/json" },
          }),
        };
      },
    },
    products,
    { market: "no", locale: "nb" },
  );
  assert.equal(products[0]?.variants[0]?.outOfStock, true);
  assert.deepEqual(avail.entries, [[validId, "OUT_OF_STOCK"]]);
  await assert.rejects(
    () => unwrapSiteDelivery({ response: new Response("fail", { status: 503 }) }),
    (err) => err instanceof Error && /** @type {any} */ (err).status === 503,
  );

  // createStorefrontLoader with ETag 304 and structuredClone isolation
  /** @type {Map<string, Response>} */
  const backing = new Map();
  const fakeCache = /** @type {Cache} */ (/** @type {unknown} */ ({
    async match(req) {
      const hit = backing.get(req.url);
      return hit ? hit.clone() : undefined;
    },
    async put(req, res) {
      backing.set(req.url, res.clone());
    },
  }));
  let etagSeen = null;
  let storefrontCalls = 0;
  const loader = createStorefrontLoader({
    client: {
      async site() {
        return { response: new Response(JSON.stringify({ name: "Nord", markets: [{ handle: "no", defaultLocale: "nb" }] }), { status: 200 }) };
      },
      async storefront(_ctx, etag) {
        storefrontCalls++;
        etagSeen = etag ?? null;
        if (etag === '"v1"') return { response: new Response(null, { status: 304 }) };
        return {
          response: new Response(JSON.stringify({ products: [{ id: "p1" }] }), {
            status: 200,
            headers: { ETag: '"v1"' },
          }),
        };
      },
    },
    origin: "https://nord.no",
    apiBaseUrl: "https://app.reai.no",
    credential: "cred-1",
    cache: fakeCache,
    freshMs: 0,
  });

  const site = await loader.getSite();
  assert.equal(site.name, "Nord");
  const snap1 = await loader.getStorefront({ market: "no", locale: "nb" });
  snap1.mutated = true;
  const snap2 = await loader.getStorefront({ market: "no", locale: "nb" });
  assert.equal(storefrontCalls, 2);
  assert.equal(etagSeen, '"v1"');
  assert.equal("mutated" in snap2, false, "cached snapshot must be structuredClone-isolated");
});

test("JSON-LD helpers build schema.org payloads and escape </script>", () => {
  const org = buildOrganizationJsonLd({
    name: "Nordic Coffee",
    url: "https://nordic.no",
    logo: "https://nordic.no/logo.png",
    sameAs: ["https://instagram.com/nordic", "http://insecure.example"],
    email: "hei@nordic.no",
  });
  assert.equal(org["@type"], "Organization");
  assert.equal(org["logo"], "https://nordic.no/logo.png");
  assert.deepEqual(org["sameAs"], ["https://instagram.com/nordic"]);

  const crumbs = buildBreadcrumbJsonLd([
    { name: "Hjem", url: "https://nordic.no/" },
    { name: "Kaffe" },
  ]);
  assert.equal(crumbs["@type"], "BreadcrumbList");
  assert.equal(/** @type {any[]} */ (crumbs["itemListElement"]).length, 2);
  assert.equal(/** @type {any[]} */ (crumbs["itemListElement"])[1].position, 2);
  assert.equal("item" in /** @type {any[]} */ (crumbs["itemListElement"])[1], false);

  const single = buildProductJsonLd({
    product: {
      title: "Espresso </script><img src=x>",
      description: "Rich roast",
      images: [{ url: "https://cdn.reai.no/a.avif" }],
      variants: [{ sku: "ESP-1", price: 199, outOfStock: false }],
    },
    site: { name: "Nordic Coffee", currency: "NOK" },
    url: "https://nordic.no/products/espresso",
  });
  assert.equal(single["@type"], "Product");
  assert.equal(single["sku"], "ESP-1");
  assert.equal(/** @type {any} */ (single["offers"])["@type"], "Offer");
  assert.equal(/** @type {any} */ (single["offers"]).price, "199.00");
  assert.equal(/** @type {any} */ (single["offers"]).availability, "https://schema.org/InStock");

  const multi = buildProductJsonLd({
    product: {
      title: "Bundle",
      images: ["https://cdn.reai.no/1.avif", "https://cdn.reai.no/2.avif"],
      variants: [
        { price: 100, outOfStock: true },
        { price: 250, outOfStock: true },
      ],
    },
    currency: "NOK",
    url: "https://nordic.no/products/bundle",
  });
  assert.equal(/** @type {any} */ (multi["offers"])["@type"], "AggregateOffer");
  assert.equal(/** @type {any} */ (multi["offers"]).lowPrice, "100.00");
  assert.equal(/** @type {any} */ (multi["offers"]).highPrice, "250.00");
  assert.equal(/** @type {any} */ (multi["offers"]).availability, "https://schema.org/OutOfStock");

  const rendered = html`<head>${renderJsonLdScript(single)}</head>`;
  assert.match(rendered, /^<head><script type="application\/ld\+json">.*<\/script><\/head>$/);
  assert.equal(rendered.includes("</script><img"), false);
  assert.equal(rendered.includes("\\u003c/script\\u003e"), true);
});

test("markets helpers normalize/strip locale prefixes and resolve markets + delivery countries", () => {
  assert.equal(normalizePathPrefix(""), "");
  assert.equal(normalizePathPrefix("/"), "");
  assert.equal(normalizePathPrefix("/nb"), "/nb");
  assert.throws(() => normalizePathPrefix("nb"), TypeError);
  assert.throws(() => normalizePathPrefix("/nb/"), TypeError);
  assert.throws(() => normalizePathPrefix("/nb?x=1"), TypeError);

  assert.equal(stripPathPrefix("/products/shoe", ""), "/products/shoe");
  assert.equal(stripPathPrefix("/nb", "/nb"), "/");
  assert.equal(stripPathPrefix("/nb/products/shoe", "/nb"), "/products/shoe");
  assert.equal(stripPathPrefix("/en/products/shoe", "/nb"), null);

  const markets = [
    { handle: "norway", countries: ["NO"], default: true },
    { handle: "eu", countries: ["DE", "SE", "DK"] },
  ];
  assert.equal(selectMarket(markets, { requested: "eu", country: "NO" })?.handle, "eu");
  assert.equal(selectMarket(markets, { saved: "eu", country: "NO" })?.handle, "eu");
  assert.equal(selectMarket(markets, { country: "SE" })?.handle, "eu");
  assert.equal(selectMarket(markets, { country: "US" })?.handle, "norway");

  assert.deepEqual(
    selectDestination(markets, { saved: "eu", savedCountry: "SE", country: "DE" }),
    { market: markets[1], country: "SE" },
  );
  assert.deepEqual(
    selectDestination(markets, { country: "DK" }),
    { market: markets[1], country: "DK" },
  );
});

test("withHsts sets HSTS only on HTTPS responses without overriding existing headers", () => {
  const httpRes = withHsts(new Response("ok"), "http://example.com/");
  assert.equal(httpRes.headers.get("Strict-Transport-Security"), null);

  const httpsRes = withHsts(new Response("ok"), "https://example.com/");
  assert.equal(httpsRes.headers.get("Strict-Transport-Security"), "max-age=31536000; includeSubDomains");

  const existing = withHsts(
    new Response("ok", { headers: { "Strict-Transport-Security": "max-age=60" } }),
    "https://example.com/",
  );
  assert.equal(existing.headers.get("Strict-Transport-Security"), "max-age=60");
});

test("sanitizeAnalyticsBatch rejects whitespace in event path", () => {
  const validId = "11111111-1111-4111-8111-111111111111";
  const validSession = "22222222-2222-4222-8222-222222222222";
  assert.equal(
    sanitizeAnalyticsBatch({
      events: [{ id: validId, sessionId: validSession, kind: "page_view", path: "/bad path" }],
    }),
    null,
  );
});

test("subscribe helpers parse JSON/form payloads and validate newsletter and stock signups", async () => {
  assert.deepEqual(parseListHandles(["Men", "women", "men"]), ["men", "women"]);
  assert.equal(parseListHandles(["bad handle!"]), null);
  assert.deepEqual(parseListHandles(undefined), []);

  const formReq = new Request("https://shop.example/reai/newsletter/subscribe", {
    method: "POST",
    headers: { "Content-Type": "application/x-www-form-urlencoded" },
    body: "email=buyer%40aiak.no&consent=true&welcomeDiscount=true&lists=men,women&cf-turnstile-response=tok_1",
  });
  const parsedForm = await parseSubscribeBody(formReq);
  assert.equal(parsedForm.ok, true);
  if (parsedForm.ok) {
    assert.equal(parsedForm.formPost, true);
    assert.equal(parsedForm.turnstileToken, "tok_1");
    assert.deepEqual(validateNewsletterPayload(parsedForm.body), {
      email: "buyer@aiak.no",
      consent: true,
      welcomeDiscount: true,
      lists: ["men", "women"],
    });
  }

  // Conflicting lists/removeLists rejected
  assert.equal(
    validateNewsletterPayload({ email: "buyer@aiak.no", consent: true, lists: ["men"], removeLists: ["men"] }),
    null,
  );
  // Missing consent rejected
  assert.equal(validateSubscribeIdentity({ email: "buyer@aiak.no", consent: false }), null);

  // Stock subscribe validates UUID variantId
  const variantId = "11111111-1111-4111-8111-111111111111";
  assert.deepEqual(
    validateStockSubscribePayload({ variantId, email: " buyer@aiak.no ", name: " Kari ", consent: true }),
    { variantId, email: "buyer@aiak.no", consent: true, name: "Kari" },
  );
  assert.equal(
    validateStockSubscribePayload({ variantId: "not-a-uuid", email: "buyer@aiak.no", consent: true }),
    null,
  );
});

test("v2.8.0 hardening: Request inputs, env.REAI_CANONICAL_HOST, bounded subscribe body, 304 guard, escapeJsonLd(undefined), timingSafeEqual", async () => {
  const req = new Request("https://demo.respiro.workers.dev/hello");
  const finalized = finalizeResponse(new Response("ok"), req);
  assert.equal(finalized.headers.get("Strict-Transport-Security"), "max-age=31536000; includeSubDomains");
  assert.equal(finalized.headers.get("X-Robots-Tag"), "noindex, nofollow");
  const hstsReq = withHsts(new Response("ok"), new Request("https://example.no/"));
  assert.equal(hstsReq.headers.get("Strict-Transport-Security"), "max-age=31536000; includeSubDomains");

  const staticWorker = createStaticSiteWorker();
  const redirectRes = await staticWorker.fetch(
    new Request("https://www.example.no/about?x=1"),
    {
      REAI_CANONICAL_HOST: "example.no",
      ASSETS: { fetch: async () => new Response("nope", { status: 200 }) },
    },
    {},
  );
  assert.equal(redirectRes.status, 301);
  assert.equal(redirectRes.headers.get("Location"), "https://example.no/about?x=1");

  const oversized = new Request("https://example.no/api/newsletter", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ email: "a@b.no", consent: true, pad: "x".repeat(200) }),
  });
  const tooLarge = await parseSubscribeBody(oversized, 64);
  assert.deepEqual(tooLarge, { ok: false, error: "too_large", formPost: false });

  const mem = new Map();
  const cache = /** @type {any} */ ({
    match: async (/** @type {Request} */ r) => mem.get(r.url)?.clone(),
    put: async (/** @type {Request} */ r, /** @type {Response} */ res) => mem.set(r.url, res.clone()),
  });
  const isolated = createIsolatedSiteCache({
    origin: "https://example.no",
    apiBaseUrl: "https://app.reai.no",
    credential: "cred-1",
    cache,
  });
  await assert.rejects(
    () => isolated.getOrFetch("site", async () => ({ status: 304, etag: '"e1"' })),
    /HTTP 304/,
  );

  assert.equal(escapeJsonLd(undefined), "null");
  assert.equal(timingSafeEqual("secret-token", "secret-token"), true);
  assert.equal(timingSafeEqual("secret-token", "secret-tokeN"), false);
  assert.equal(timingSafeEqual("short", "longer"), false);
});

test("v2.10.0 Early Hints Link builder and Speculation-Rules JSON route", async () => {
  assert.equal(
    buildEarlyHintsLink([
      { href: "/styles.css", as: "style" },
      { href: "/fonts/inter.woff2", as: "font", crossorigin: true },
      { href: "/hero.avif", as: "image", fetchpriority: "high" },
      { href: "/bad\r\ninject", as: "style" },
    ]),
    "</styles.css>; rel=preload; as=style, </fonts/inter.woff2>; rel=preload; as=font; crossorigin, </hero.avif>; rel=preload; as=image; fetchpriority=high",
  );

  assert.equal(handleSpeculationRulesRoute(new Request("https://shop.no/other")), null);
  assert.equal(handleSpeculationRulesRoute(new Request(`https://shop.no${SPECULATION_RULES_PATH}`, { method: "POST" })), null);

  const res = handleSpeculationRulesRoute(new Request(`https://shop.no${SPECULATION_RULES_PATH}`));
  assert.ok(res);
  assert.equal(res.status, 200);
  assert.equal(res.headers.get("Content-Type"), "application/speculationrules+json; charset=utf-8");
  assert.equal(res.headers.get("Strict-Transport-Security"), "max-age=31536000; includeSubDomains");
  const json = /** @type {any} */ (await res.json());
  assert.equal(json.prefetch[0].eagerness, "moderate");
  assert.equal(json.prefetch[0].source, "document");
});

test("createStaticSiteWorker caches native 301 redirects from _redirects and respects explicit _headers Cache-Control", async () => {
  const worker = createStaticSiteWorker({ canonicalHost: "example.no" });
  const env = {
    ASSETS: {
      async fetch(request) {
        const { pathname } = new URL(request.url);
        if (pathname === "/old") {
          return new Response(null, { status: 301, headers: { Location: "/new" } });
        }
        if (pathname === "/custom.css") {
          return new Response("body{}", {
            status: 200,
            headers: { "Content-Type": "text/css", "Cache-Control": "public, max-age=86400" },
          });
        }
        return new Response("Not found", { status: 404 });
      },
    },
  };

  const redir = await worker.fetch(new Request("https://example.no/old"), env, {});
  assert.equal(redir.status, 301);
  assert.equal(redir.headers.get("Location"), "/new");
  assert.equal(redir.headers.get("Cache-Control"), "public, max-age=3600");
  assert.match(redir.headers.get("Strict-Transport-Security") || "", /max-age=/);

  const customAsset = await worker.fetch(new Request("https://example.no/custom.css"), env, {});
  assert.equal(customAsset.headers.get("Cache-Control"), "public, max-age=86400");

  const missing = await worker.fetch(new Request("https://example.no/missing"), env, {});
  assert.equal(missing.status, 404);
  assert.equal(missing.headers.get("Cache-Control"), "no-store");
});

test("v2.12.0 hardening: cache in-flight dedup, checkbox on + locale, turnstile token bound, dom SVG/JS URI guard, robots 405, ReaiSiteClient https + status", async () => {
  // 1. Cache in-flight deduplication
  let fetchCalls = 0;
  const cache = createIsolatedSiteCache({
    origin: "https://shop.no",
    apiBaseUrl: "https://app.reai.no",
    credential: "tok",
    cache: /** @type {any} */ ({ match: async () => undefined, put: async () => undefined }),
  });
  const [r1, r2] = await Promise.all([
    cache.getOrFetch("storefront", async () => {
      fetchCalls++;
      await new Promise((resolve) => setTimeout(resolve, 15));
      return { status: 200, data: { ok: true } };
    }),
    cache.getOrFetch("storefront", async () => {
      fetchCalls++;
      return { status: 200, data: { ok: true } };
    }),
  ]);
  assert.equal(fetchCalls, 1);
  assert.deepEqual(r1, { ok: true });
  assert.deepEqual(r2, { ok: true });

  // 2. HTML form checkbox "on" + optional locale
  const formReq = new Request("https://shop.no/api/newsletter", {
    method: "POST",
    headers: { "Content-Type": "application/x-www-form-urlencoded" },
    body: "email=buyer@aiak.no&consent=on&locale=nb-NO",
  });
  const parsed = await parseSubscribeBody(formReq);
  assert.equal(parsed.ok, true);
  if (parsed.ok) {
    assert.deepEqual(validateNewsletterPayload(parsed.body), {
      email: "buyer@aiak.no",
      consent: true,
      locale: "nb-NO",
    });
  }

  // 3. Turnstile > 2048 byte token rejected before fetch
  let turnstileCalled = false;
  const overToken = await verifyTurnstileToken({
    token: "a".repeat(2049),
    secret: "sec",
    fetch: async () => {
      turnstileCalled = true;
      return Response.json({ success: true });
    },
  });
  assert.equal(overToken.ok, false);
  assert.equal(turnstileCalled, false);

  // 4. handleWorkersDevRobots rejects POST with 405
  const postRobots = handleWorkersDevRobots(
    new Request("https://demo.respiro.workers.dev/robots.txt", { method: "POST" }),
  );
  assert.equal(postRobots?.status, 405);

  // 5. handleCanonicalRedirect includes Cache-Control
  const redir = handleCanonicalRedirect(new Request("https://www.shop.no/"), { canonicalHost: "shop.no" });
  assert.equal(redir?.status, 301);
  assert.equal(redir?.headers.get("Cache-Control"), "public, max-age=3600");

  // 6. ReaiSiteClient rejects remote http:// and exposes checkoutSessionStatus
  assert.throws(() => new ReaiSiteClient({ baseUrl: "http://evil.example", token: "tok" }), /https:\/\//);
  let statusUrl = "";
  const client = new ReaiSiteClient({
    baseUrl: "https://app.reai.no",
    token: "tok",
    fetch: async (input) => {
      statusUrl = String(input);
      return Response.json({ status: "PAID" });
    },
  });
  const statusRes = await client.checkoutSessionStatus("abc123");
  assert.equal(statusUrl, "https://app.reai.no/site/v1/commerce/checkout-sessions/abc123/status");
  assert.equal(statusRes.response.status, 200);
});

test("ReaiPublicApiClient blocks dot-segment traversal out of /api/* and allows [::1] for local dev", async () => {
  const client = new ReaiPublicApiClient({
    token: "reai_test_token",
    baseUrl: "http://[::1]:8080",
    fetch: async () => new Response(JSON.stringify({ ok: true }), { status: 200, headers: { "Content-Type": "application/json" } }),
  });
  await assert.rejects(
    () => client.request("GET", "/api/customers/../../internal"),
    /escaped \/api\/\* boundary/i,
  );
  await assert.rejects(
    () => client.request("GET", "/api/..\\internal"),
    /relative \/api\/\.\.\. path/i,
  );
  const ok = await client.request("GET", "/api/sites");
  assert.deepEqual(ok, { ok: true });
});

test("createStaticSiteWorker and withAssetHeaders preserve caching on 304 Not Modified and 301 redirects", async () => {
  const worker = createStaticSiteWorker({ canonicalHost: "example.com" });
  const notModified = await worker.fetch(
    new Request("https://example.com/about", { headers: { "If-None-Match": '"abc"' } }),
    {
      ASSETS: {
        fetch: async () => new Response(null, { status: 304, headers: { ETag: '"abc"' } }),
      },
    },
    /** @type {any} */ ({}),
  );
  assert.equal(notModified.status, 304);
  assert.notEqual(notModified.headers.get("Cache-Control"), "no-store");
  assert.match(notModified.headers.get("Cache-Control") || "", /public/);

  const wrapped304 = withAssetHeaders(
    new Response(null, { status: 304, headers: { ETag: '"v1"' } }),
    new Request("https://example.com/styles.css"),
  );
  assert.equal(wrapped304.status, 304);
  assert.equal(wrapped304.headers.get("Cache-Control"), REVALIDATE_CACHE);

  const wrapped301 = withAssetHeaders(
    new Response(null, { status: 301, headers: { Location: "/new" } }),
    new Request("https://example.com/old"),
  );
  assert.equal(wrapped301.status, 301);
  assert.equal(wrapped301.headers.get("Cache-Control"), "public, max-age=3600");
});

test("withLinkPrefetch serves the rules and marks pages, and leaves everything else alone", async () => {
  const reply = (/** @type {string} */ path) => {
    if (path === "/") return new Response("page", { headers: { "Content-Type": "text/html; charset=utf-8", "Set-Cookie": "a=1" } });
    if (path === "/about" || path === "/styles.css") return new Response(null, { status: 304 });
    if (path === "/own") return new Response("page", { headers: { "Content-Type": "text/html", "Speculation-Rules": '"/own.json"' } });
    if (path === "/gone") return new Response("gone", { status: 404, headers: { "Content-Type": "text/html" } });
    return Response.json({ ok: true });
  };
  const scheduled = () => {};
  const worker = withLinkPrefetch({
    fetch: (/** @type {Request} */ request) => reply(new URL(request.url).pathname),
    scheduled,
  });
  const get = (/** @type {string} */ path) => worker.fetch(new Request(`https://shop.no${path}`));
  const header = async (/** @type {string} */ path) => (await get(path)).headers.get("Speculation-Rules");

  assert.equal(worker.scheduled, scheduled);
  assert.equal(await header("/"), `"${SPECULATION_RULES_PATH}"`);
  assert.equal((await get("/")).headers.get("Set-Cookie"), "a=1");
  assert.equal(await header("/about"), `"${SPECULATION_RULES_PATH}"`);
  assert.equal(await header("/own"), '"/own.json"');
  for (const path of ["/styles.css", "/gone", "/data"]) assert.equal(await header(path), null, path);

  const rules = /** @type {any} */ (await (await get(SPECULATION_RULES_PATH)).json());
  const excluded = rules.prefetch[0].where.and[1].not.href_matches;
  for (const path of ["/cart", "/en/cart", "/account/login", "/checkout/1", "/nb/admin"]) {
    assert.ok(excluded.some((/** @type {string} */ pathname) => new URLPattern({ pathname }).test({ pathname: path })), path);
  }
  assert.ok(!excluded.some((/** @type {string} */ pathname) => new URLPattern({ pathname }).test({ pathname: "/products/shoe" })));
});

test("static sites fetch the next page on hover or tap", async () => {
  const worker = createStaticSiteWorker();
  const env = { ASSETS: { fetch: async () => new Response("page", { headers: { "Content-Type": "text/html" } }) } };
  const page = await worker.fetch(new Request("https://site.no/"), env);
  assert.equal(page.headers.get("Speculation-Rules"), `"${SPECULATION_RULES_PATH}"`);
  assert.equal((await worker.fetch(new Request(`https://site.no${SPECULATION_RULES_PATH}`), env)).status, 200);
});

test("shareImageUrl swaps ReAI product images for the JPEG that every link preview can show", () => {
  const base = "https://app.reai.no/media/product-images/01a037cd-3012-728f-ad77-3e6ae8f6defe";
  assert.equal(shareImageUrl(`${base}/lamp.avif`), `${base}/jpeg/lamp.jpg`);
  assert.equal(shareImageUrl(`${base}/960/lamp.avif`), `${base}/jpeg/lamp.jpg`);
  assert.equal(shareImageUrl(`${base}/jpeg/lamp.jpg`), `${base}/jpeg/lamp.jpg`);
  assert.equal(shareImageUrl("https://shop.example/assets/og-image.jpg"), "https://shop.example/assets/og-image.jpg");
  assert.equal(shareImageUrl(null), "");
});

test("a JSON-LD script renders in a plain template string", () => {
  assert.equal(`${renderJsonLdScript({ name: "A" })}`, '<script type="application/ld+json">{"name":"A"}</script>');
  assert.equal(html`${renderJsonLdScript({ name: "A" })}`, '<script type="application/ld+json">{"name":"A"}</script>');
});

test("multi-domain canonical redirects and host-based market selection", async () => {
  const redirNo = handleCanonicalRedirect(new Request("https://www.brand.no/shop?a=1"), {
    canonicalHosts: ["brand.no", "brand.com", "www.brand.se"],
  });
  assert.equal(redirNo?.status, 301);
  assert.equal(redirNo?.headers.get("Location"), "https://brand.no/shop?a=1");

  const redirCom = handleCanonicalRedirect(new Request("https://www.brand.com/cart"), {
    canonicalHosts: ["brand.no", "brand.com", "www.brand.se"],
  });
  assert.equal(redirCom?.status, 301);
  assert.equal(redirCom?.headers.get("Location"), "https://brand.com/cart");

  // Explicit www canonical host is never stripped
  assert.equal(
    handleCanonicalRedirect(new Request("https://www.brand.se/"), {
      canonicalHosts: ["brand.no", "brand.com", "www.brand.se"],
    }),
    null,
  );

  const staticWorker = createStaticSiteWorker();
  const env = {
    REAI_CANONICAL_HOSTS: "brand.no,brand.com",
    ASSETS: { fetch: async () => new Response("ok", { headers: { "Content-Type": "text/html" } }) },
  };
  const workerRedir = await staticWorker.fetch(new Request("https://www.brand.com/en"), env);
  assert.equal(workerRedir.status, 301);
  assert.equal(workerRedir.headers.get("Location"), "https://brand.com/en");

  const markets = [
    { handle: "no", domain: "brand.no", countries: ["NO"], default: true },
    { handle: "se", domain: "brand.se", countries: ["SE"] },
    { handle: "intl", domain: "brand.com", countries: ["US", "GB"] },
  ];
  assert.equal(selectMarket(markets, { host: "brand.se", saved: "no" })?.handle, "se");
  assert.equal(selectMarket(markets, { host: "www.brand.com", country: "NO" })?.handle, "intl");
  assert.equal(selectMarket(markets, { requested: "no", host: "brand.se" })?.handle, "no");
  assert.deepEqual(selectDestination(markets, { host: "brand.se", country: "NO" }), {
    market: markets[1],
    country: "SE",
  });
});

test("createIsolatedSiteCache serves warm hits from L1 memory without touching caches.default", async () => {
  let matchCalls = 0;
  let fetchCalls = 0;
  /** @type {Map<string, Response>} */
  const backing = new Map();
  const fakeCache = /** @type {Cache} */ (/** @type {unknown} */ ({
    async match(req) {
      matchCalls++;
      const hit = backing.get(req.url);
      return hit ? hit.clone() : undefined;
    },
    async put(req, res) {
      backing.set(req.url, res.clone());
    },
  }));

  const cache = createIsolatedSiteCache({
    origin: "https://shop.no",
    apiBaseUrl: "https://app.reai.no",
    credential: "cred-mem",
    cache: fakeCache,
    freshSeconds: 60,
  });

  const r1 = await cache.getOrFetch("catalog", async () => {
    fetchCalls++;
    return { status: 200, data: { items: [1, 2, 3] }, etag: '"v1"' };
  });
  const r2 = await cache.getOrFetch("catalog", async () => {
    fetchCalls++;
    return { status: 200, data: { items: [9] }, etag: '"v2"' };
  });

  assert.deepEqual(r1, { items: [1, 2, 3] });
  assert.deepEqual(r2, { items: [1, 2, 3] });
  assert.equal(fetchCalls, 1);
  assert.equal(matchCalls, 1, "second warm read should hit L1 memory cache without caches.default.match");
});

test("buildSitemapXml supports hreflang alternates and buildSitemapIndexXml builds standards-compliant sitemap indexes", () => {
  const localized = buildSitemapXml([
    {
      loc: "https://shop.example/no/",
      lastmod: "2027-01-02",
      alternates: [
        { hreflang: "x-default", href: "https://shop.example/" },
        { hreflang: "nb-NO", href: "https://shop.example/no/" },
        { hreflang: "sv-SE", href: "http://insecure.example/se/" },
      ],
    },
  ]);
  assert.match(localized, /xmlns:xhtml="http:\/\/www\.w3\.org\/1999\/xhtml"/);
  assert.match(localized, /<xhtml:link rel="alternate" hreflang="nb-NO" href="https:\/\/shop\.example\/no\/"\/>/);
  assert.ok(!localized.includes("insecure.example"));

  const index = buildSitemapIndexXml([
    { loc: "https://shop.example/sitemap-no.xml", lastmod: "2027-01-02" },
    "https://shop.example/sitemap-se.xml",
    "http://insecure.example/sitemap.xml",
  ]);
  assert.match(index, /<sitemapindex xmlns="http:\/\/www\.sitemaps\.org\/schemas\/sitemap\/0\.9">/);
  assert.match(index, /<sitemap><loc>https:\/\/shop\.example\/sitemap-no\.xml<\/loc><lastmod>2027-01-02<\/lastmod><\/sitemap>/);
  assert.match(index, /<sitemap><loc>https:\/\/shop\.example\/sitemap-se\.xml<\/loc><\/sitemap>/);
  assert.ok(!index.includes("insecure.example"));
});
