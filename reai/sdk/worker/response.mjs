/**
 * Concise, secure HTTP response builders for ReAI Cloudflare Workers.
 * Guarantees security headers, UTF-8 Content-Type, and `Cache-Control: no-store` on non-2xx responses.
 */

import { applySecurityHeaders } from "./security.mjs";

const STATIC_ASSET_RE =
  /\.(?:avif|css|ico|jpe?g|js|mjs|json|map|mp4|png|svg|webm|webp|woff2)$/i;

export const DEFAULT_PUBLIC_ASSET_CACHE = "public, max-age=86400";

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
      ? (options.cacheControl ?? "public, max-age=300, stale-while-revalidate=3600")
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
  if (response.ok) {
    const isStatic = STATIC_ASSET_RE.test(url.pathname);
    headers.set(
      "Cache-Control",
      isStatic
        ? (options.staticCacheControl ?? "public, max-age=3600, stale-while-revalidate=86400")
        : (options.pageCacheControl ?? "public, max-age=300, stale-while-revalidate=3600"),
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
 * and explicit Cache-Control (`public, max-age=86400` by default).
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
  const assetRequest = new Request(assetUrl.toString(), { method: request.method });
  const response = await env.ASSETS.fetch(assetRequest);
  const headers = new Headers(response.headers);
  applySecurityHeaders(headers, options.csp ? { url, csp: options.csp } : { url });
  headers.set(
    "Cache-Control",
    response.ok ? (options.cacheControl ?? DEFAULT_PUBLIC_ASSET_CACHE) : "no-store",
  );
  return new Response(request.method === "HEAD" ? null : response.body, {
    status: response.status,
    statusText: response.statusText,
    headers,
  });
}
