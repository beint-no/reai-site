/**
 * Concise, secure HTTP response builders for ReAI Cloudflare Workers.
 * Guarantees security headers, UTF-8 Content-Type, and `Cache-Control: no-store` on non-2xx responses.
 */

import { applySecurityHeaders } from "./security.mjs";

const STATIC_ASSET_RE =
  /\.(?:avif|css|ico|jpe?g|js|mjs|json|map|mp4|png|svg|webm|webp|woff2)$/i;

const CSS_JS_RE = /\.(?:css|m?js)$/i;

export const DEFAULT_PUBLIC_ASSET_CACHE = "public, max-age=86400";
/** The browser keeps the file but asks before using it, so a deploy shows at once. Unchanged files are not sent again. */
export const REVALIDATE_CACHE = "public, max-age=0, must-revalidate";
export const SPECULATION_RULES_PATH = "/reai/speculation-rules.json";

/** Personal pages, also behind a language prefix such as `/en/cart`. */
const DEFAULT_SPECULATION_EXCLUDE = [
  "/reai/*",
  "/api/*",
  ...["admin", "account", "checkout", "cart", "handlekurv", "order", "search"].flatMap((name) => [
    `/${name}*`,
    `/*/${name}*`,
  ]),
];

/** Links that do something when opened, such as choosing a market or logging out. */
const NO_PREFETCH_LINKS =
  '[rel~=nofollow], [download], [data-no-prefetch], [href*="market="], [href*="country="], [href*="logout"]';

/**
 * Build an RFC 8288 `Link` preload header string for Cloudflare 103 Early Hints.
 * @param {ReadonlyArray<{
 *   href: string,
 *   as: "style" | "script" | "image" | "font",
 *   crossorigin?: boolean,
 *   fetchpriority?: "high" | "low",
 * }>} preloads
 * @returns {string}
 */
export function buildEarlyHintsLink(preloads) {
  /** @type {string[]} */
  const parts = [];
  for (const item of preloads) {
    const href = typeof item?.href === "string" ? item.href.trim() : "";
    if (!href || /[\r\n<>;,]/.test(href)) continue;
    let entry = `<${href}>; rel=preload; as=${item.as}`;
    if (item.crossorigin) entry += "; crossorigin";
    if (item.fetchpriority) entry += `; fetchpriority=${item.fetchpriority}`;
    parts.push(entry);
  }
  return parts.join(", ");
}

/**
 * Serve a same-origin `application/speculationrules+json` document for the `Speculation-Rules`
 * HTTP header so browsers prefetch product/content pages on hover/tap without relaxing CSP
 * (`script-src 'self'`).
 *
 * Returns `null` when the request is not GET/HEAD for `options.path` (default `/reai/speculation-rules.json`).
 *
 * @param {Request} request
 * @param {{
 *   path?: string,
 *   include?: string | readonly string[],
 *   exclude?: readonly string[],
 *   eagerness?: "conservative" | "moderate" | "eager",
 *   cacheControl?: string,
 *   csp?: string,
 * }} [options]
 * @returns {Response | null}
 */
export function handleSpeculationRulesRoute(request, options = {}) {
  if (request.method !== "GET" && request.method !== "HEAD") {
    return null;
  }
  const url = new URL(request.url);
  const routePath = options.path ?? SPECULATION_RULES_PATH;
  if (url.pathname !== routePath) {
    return null;
  }
  const rules = {
    prefetch: [
      {
        source: "document",
        where: {
          and: [
            { href_matches: options.include ?? "/*" },
            { not: { href_matches: options.exclude ?? DEFAULT_SPECULATION_EXCLUDE } },
            { not: { selector_matches: NO_PREFETCH_LINKS } },
          ],
        },
        eagerness: options.eagerness ?? "moderate",
      },
    ],
  };
  const headers = new Headers({
    "Content-Type": "application/speculationrules+json; charset=utf-8",
    "Cache-Control": options.cacheControl ?? "public, max-age=3600",
  });
  applySecurityHeaders(headers, options.csp ? { url, csp: options.csp } : { url });
  return new Response(request.method === "HEAD" ? null : `${JSON.stringify(rules)}\n`, {
    status: 200,
    headers,
  });
}

/**
 * Wrap a Worker so browsers fetch the next page when a visitor hovers over or taps a link.
 * Serves the rules and adds the `Speculation-Rules` header to pages. Only the page itself is fetched:
 * its scripts do not run, so nothing is counted before the visitor opens it.
 * `createStaticSiteWorker` already does this.
 *
 * @template {{ fetch: (request: any, env: any, ctx: any) => Response | Promise<Response> }} T
 * @param {T} worker
 * @param {Parameters<typeof handleSpeculationRulesRoute>[1]} [options]
 * @returns {Omit<T, "fetch"> & { fetch: (request: Request, env?: any, ctx?: any) => Promise<Response> }}
 */
export function withLinkPrefetch(worker, options = {}) {
  return {
    ...worker,
    async fetch(request, env, ctx) {
      const rules = handleSpeculationRulesRoute(request, options);
      if (rules) return rules;
      const response = await worker.fetch(request, env, ctx);
      const page =
        response.status === 200
          ? (response.headers.get("Content-Type") ?? "").includes("text/html")
          : response.status === 304 && !/\.\w+$/.test(new URL(request.url).pathname);
      if (!page || response.headers.has("Speculation-Rules")) return response;
      const headers = new Headers(response.headers);
      headers.set("Speculation-Rules", `"${options.path ?? SPECULATION_RULES_PATH}"`);
      return new Response(response.body, { status: response.status, statusText: response.statusText, headers });
    },
  };
}

/**
 * Build an HTML Response with ReAI baseline security headers and safe Cache-Control defaults.
 * @param {string} html
 * @param {{
 *   url: URL,
 *   status?: number,
 *   cacheControl?: string,
 *   csp?: string,
 *   headers?: Record<string, string>,
 * }} options
 */
export function htmlResponse(html, options) {
  const status = options.status ?? 200;
  const headers = new Headers({
    "Content-Type": "text/html; charset=utf-8",
    "Cache-Control": status >= 200 && status < 300
      ? (options.cacheControl ?? "public, max-age=60, stale-while-revalidate=300")
      : "no-store",
  });
  if (options.headers) {
    for (const [k, v] of Object.entries(options.headers)) headers.set(k, v);
  }
  applySecurityHeaders(headers, options.csp ? { url: options.url, csp: options.csp } : { url: options.url });
  return new Response(html, { status, headers });
}

/**
 * Build a JSON Response with ReAI baseline security headers (defaults to `Cache-Control: no-store`).
 * @param {unknown} data
 * @param {{
 *   url: URL,
 *   status?: number,
 *   cacheControl?: string,
 *   csp?: string,
 *   headers?: Record<string, string>,
 * }} options
 */
export function jsonResponse(data, options) {
  const status = options.status ?? 200;
  const headers = new Headers({
    "Content-Type": "application/json; charset=utf-8",
    "Cache-Control": options.cacheControl ?? "no-store",
  });
  if (options.headers) {
    for (const [k, v] of Object.entries(options.headers)) headers.set(k, v);
  }
  applySecurityHeaders(headers, options.csp ? { url: options.url, csp: options.csp } : { url: options.url });
  return new Response(JSON.stringify(data), { status, headers });
}

/**
 * Cache policy for a static file: CSS and JavaScript are always checked for a new version.
 * @param {string} pathname
 * @param {string} otherFiles policy for images, fonts and other files
 */
export function assetCacheControl(pathname, otherFiles) {
  return CSS_JS_RE.test(pathname) ? REVALIDATE_CACHE : otherFiles;
}

/**
 * Wrap an `env.ASSETS.fetch(request)` Response with baseline ReAI security headers and cache policy.
 * @param {Response} response
 * @param {Request} request
 * @param {{
 *   csp?: string,
 *   staticCacheControl?: string,
 *   pageCacheControl?: string,
 * }} [options]
 */
export function withAssetHeaders(response, request, options = {}) {
  const url = new URL(request.url);
  const headers = new Headers(response.headers);
  applySecurityHeaders(headers, options.csp ? { url, csp: options.csp } : { url });
  if (response.status === 301 || response.status === 308) {
    if (!headers.get("Cache-Control")) {
      headers.set("Cache-Control", "public, max-age=3600");
    }
  } else if (response.status === 302 || response.status === 303 || response.status === 307) {
    if (!headers.get("Cache-Control")) {
      headers.set("Cache-Control", "no-store");
    }
  } else if (response.ok || response.status === 304) {
    const isStatic = STATIC_ASSET_RE.test(url.pathname);
    headers.set(
      "Cache-Control",
      isStatic
        ? assetCacheControl(url.pathname, options.staticCacheControl ?? "public, max-age=3600, stale-while-revalidate=86400")
        : (options.pageCacheControl ?? REVALIDATE_CACHE),
    );
  } else {
    headers.set("Cache-Control", "no-store");
  }
  return new Response(response.body, {
    status: response.status,
    statusText: response.statusText,
    headers,
  });
}

/**
 * Serve explicitly allowlisted public assets (such as email logos or verification files)
 * directly from `env.ASSETS` before auth/password gates, with baseline security headers
 * and explicit Cache-Control (`public, max-age=86400` by default, CSS and JavaScript always revalidate).
 *
 * Accepts either:
 * - an array/Set of exact pathnames served as-is from `env.ASSETS` (e.g. `["/email-logo.png"]`), or
 * - an alias map from public pathname to `env.ASSETS` pathname
 *   (e.g. `{ "/lopeklar-epostlogo.png": "/assets/img/email-logo.png" }`).
 *
 * Returns `null` when the request method is not GET/HEAD or the pathname is not in `routes`.
 *
 * @param {Request} request
 * @param {{ ASSETS?: { fetch(input: Request | string): Promise<Response> } }} env
 * @param {readonly string[] | ReadonlySet<string> | Record<string, string>} routes
 * @param {{
 *   cacheControl?: string,
 *   csp?: string,
 * }} [options]
 * @returns {Promise<Response | null>}
 */
export async function handlePublicAssetRoutes(request, env, routes, options = {}) {
  if (request.method !== "GET" && request.method !== "HEAD") {
    return null;
  }
  const url = new URL(request.url);
  /** @type {string | null} */
  let assetPath = null;
  if (routes instanceof Set) {
    if (routes.has(url.pathname)) assetPath = url.pathname;
  } else if (Array.isArray(routes)) {
    if (routes.includes(url.pathname)) assetPath = url.pathname;
  } else if (routes && typeof routes === "object") {
    if (Object.hasOwn(routes, url.pathname)) {
      const target = /** @type {Record<string, string>} */ (routes)[url.pathname];
      if (typeof target === "string" && target.startsWith("/")) {
        assetPath = target;
      }
    }
  }
  if (!assetPath) {
    return null;
  }
  if (!env?.ASSETS?.fetch) {
    throw new Error("handlePublicAssetRoutes requires an env.ASSETS binding");
  }
  const assetUrl = new URL(assetPath, url.origin);
  const etag = request.headers.get("If-None-Match");
  const assetRequest = new Request(assetUrl.toString(), {
    method: request.method,
    headers: etag ? { "If-None-Match": etag } : {},
  });
  const response = await env.ASSETS.fetch(assetRequest);
  const headers = new Headers(response.headers);
  applySecurityHeaders(headers, options.csp ? { url, csp: options.csp } : { url });
  headers.set(
    "Cache-Control",
    response.ok || response.status === 304
      ? (options.cacheControl ?? assetCacheControl(assetPath, DEFAULT_PUBLIC_ASSET_CACHE))
      : "no-store",
  );
  return new Response(request.method === "HEAD" ? null : response.body, {
    status: response.status,
    statusText: response.statusText,
    headers,
  });
}
